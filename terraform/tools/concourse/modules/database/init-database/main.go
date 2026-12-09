package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/url"
	"strconv"
	"time"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

const (
	targetUsername = "concourse-user"
	cloneSuffix    = "_clone"
	passwordLength = 32
	alphanumeric   = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	stagePending = "AWSPENDING"
	stageCurrent = "AWSCURRENT"
)

// Event matches the incoming Lambda JSON payload.
type Event struct {
	MasterSecretARN string `json:"masterSecretARN"`
	UserSecretARN   string `json:"userSecretARN"`
}

// UnmarshalJSON accepts both camelCase and PascalCase secret ARN keys.
func (e *Event) UnmarshalJSON(data []byte) error {
	var raw struct {
		MasterSecretARN       string `json:"masterSecretARN"`
		MasterSecretARNPascal string `json:"MasterSecretARN"`
		UserSecretARN         string `json:"userSecretARN"`
		UserSecretARNPascal   string `json:"UserSecretARN"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	e.MasterSecretARN = raw.MasterSecretARN
	if e.MasterSecretARN == "" {
		e.MasterSecretARN = raw.MasterSecretARNPascal
	}
	e.UserSecretARN = raw.UserSecretARN
	if e.UserSecretARN == "" {
		e.UserSecretARN = raw.UserSecretARNPascal
	}
	return nil
}

// Response provides status feedback for both roles and the user secret.
type Response struct {
	Username       string `json:"username"`
	Status         string `json:"status"`
	CloneUsername  string `json:"cloneUsername"`
	CloneStatus    string `json:"cloneStatus"`
	UserSecretSync string `json:"userSecretSync"`
}

// RDSSecret represents the standard AWS RDS Secrets Manager JSON format.
type RDSSecret struct {
	Engine               string `json:"engine,omitempty"`
	Username             string `json:"username"`
	Password             string `json:"password"`
	Host                 string `json:"host"`
	Port                 int    `json:"port"`
	DBName               string `json:"dbname,omitempty"`
	DBInstanceIdentifier string `json:"dbInstanceIdentifier,omitempty"`
}

// SecretsManagerAPI defines the Secrets Manager operations used by Handler.
type SecretsManagerAPI interface {
	GetSecretValue(ctx context.Context, params *secretsmanager.GetSecretValueInput, optFns ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error)
	DescribeSecret(ctx context.Context, params *secretsmanager.DescribeSecretInput, optFns ...func(*secretsmanager.Options)) (*secretsmanager.DescribeSecretOutput, error)
	PutSecretValue(ctx context.Context, params *secretsmanager.PutSecretValueInput, optFns ...func(*secretsmanager.Options)) (*secretsmanager.PutSecretValueOutput, error)
	UpdateSecretVersionStage(ctx context.Context, params *secretsmanager.UpdateSecretVersionStageInput, optFns ...func(*secretsmanager.Options)) (*secretsmanager.UpdateSecretVersionStageOutput, error)
}

type Handler struct {
	smClient SecretsManagerAPI
	sslMode  string // defaults to "require" when empty
}

func (h *Handler) HandleRequest(ctx context.Context, event Event) (Response, error) {
	if event.MasterSecretARN == "" {
		return Response{}, fmt.Errorf("masterSecretARN is required")
	}
	if event.UserSecretARN == "" {
		return Response{}, fmt.Errorf("userSecretARN is required")
	}

	// 1. Fetch master credentials from Secrets Manager
	secretOut, err := h.smClient.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(event.MasterSecretARN),
	})
	if err != nil {
		return Response{}, fmt.Errorf("failed to retrieve master secret: %w", err)
	}
	if secretOut.SecretString == nil {
		return Response{}, fmt.Errorf("secret %s does not contain a string payload", event.MasterSecretARN)
	}

	var masterCreds RDSSecret
	if err := json.Unmarshal([]byte(*secretOut.SecretString), &masterCreds); err != nil {
		return Response{}, fmt.Errorf("failed to unmarshal secret JSON: %w", err)
	}

	if masterCreds.Engine == "" {
		masterCreds.Engine = "postgres"
	}
	if masterCreds.Port == 0 {
		masterCreds.Port = 5432
	}
	if masterCreds.DBName == "" {
		masterCreds.DBName = "postgres"
	}

	// 2. Connect to PostgreSQL
	sslMode := h.sslMode
	if sslMode == "" {
		sslMode = "require"
	}

	connURL := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(masterCreds.Username, masterCreds.Password),
		Host:     net.JoinHostPort(masterCreds.Host, strconv.Itoa(masterCreds.Port)),
		Path:     masterCreds.DBName,
		RawQuery: "sslmode=" + sslMode,
	}

	conn, err := pgx.Connect(ctx, connURL.String())
	if err != nil {
		return Response{}, fmt.Errorf("failed to connect to postgres: %w", err)
	}
	defer conn.Close(ctx)

	// 3. Reconcile users and manage staged secret lifecycle
	cloneUsername := targetUsername + cloneSuffix
	status, cloneStatus, secretSync, err := h.reconcileDatabaseUsers(
		ctx,
		conn,
		masterCreds,
		event.UserSecretARN,
		targetUsername,
		cloneUsername,
	)
	if err != nil {
		return Response{}, err
	}

	return Response{
		Username:       targetUsername,
		Status:         status,
		CloneUsername:  cloneUsername,
		CloneStatus:    cloneStatus,
		UserSecretSync: secretSync,
	}, nil
}

func (h *Handler) reconcileDatabaseUsers(
	ctx context.Context,
	conn *pgx.Conn,
	masterCreds RDSSecret,
	userSecretARN string,
	username string,
	cloneUsername string,
) (primaryAction string, cloneAction string, secretSync string, retErr error) {
	// Acquire session-level 64-bit advisory locks in deterministic order so locks are held
	// across both the database commit and the Secrets Manager AWSPENDING -> AWSCURRENT promotion.
	for _, lockKey := range []string{username, cloneUsername} {
		if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock(hashtextextended($1, 0))", lockKey); err != nil {
			return "", "", "", fmt.Errorf("failed to acquire advisory lock for %s: %w", lockKey, err)
		}
		key := lockKey
		defer func() {
			unlockCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			_, _ = conn.Exec(unlockCtx, "SELECT pg_advisory_unlock(hashtextextended($1, 0))", key)
		}()
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var pendingVersionID string
	var prevCurrentVersionID string

	// If the transaction fails after staging AWSPENDING, clean up the pending secret version.
	// Uses context.WithoutCancel so cleanup still completes if the request context timed out.
	defer func() {
		if retErr != nil && pendingVersionID != "" {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if cleanupErr := h.removePendingSecretVersion(cleanupCtx, userSecretARN, pendingVersionID); cleanupErr != nil {
				retErr = errors.Join(retErr, fmt.Errorf("failed to clean up pending secret version %s: %w", pendingVersionID, cleanupErr))
			}
		}
	}()

	exists, err := roleExists(ctx, tx, username)
	if err != nil {
		return "", "", "", err
	}

	secretSync = "unchanged"

	buildUserSecret := func(password string) RDSSecret {
		return RDSSecret{
			Engine:               masterCreds.Engine,
			Username:             username,
			Password:             password,
			Host:                 masterCreds.Host,
			Port:                 masterCreds.Port,
			DBName:               masterCreds.DBName,
			DBInstanceIdentifier: masterCreds.DBInstanceIdentifier,
		}
	}

	if !exists {
		newPassword, err := generateAlphanumericPassword(passwordLength)
		if err != nil {
			return "", "", "", fmt.Errorf("failed to generate random password: %w", err)
		}
		quotedIdent := pgx.Identifier{username}.Sanitize()
		ddl := fmt.Sprintf(
			"CREATE ROLE %s WITH LOGIN INHERIT NOSUPERUSER CREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '%s'",
			quotedIdent,
			newPassword,
		)
		if _, err := tx.Exec(ctx, ddl); err != nil {
			return "", "", "", fmt.Errorf("failed to create role %s: %w", username, err)
		}
		primaryAction = "created"

		// Stage secret as AWSPENDING while the DB transaction remains open
		pendingVersionID, prevCurrentVersionID, err = h.stagePendingSecret(ctx, userSecretARN, buildUserSecret(newPassword))
		if err != nil {
			return "", "", "", err
		}
	} else {
		needsSecretSync, err := h.needsSecretRecovery(ctx, userSecretARN, username, masterCreds.Host, masterCreds.Port)
		if err != nil {
			return "", "", "", err
		}

		if needsSecretSync {
			newPassword, err := generateAlphanumericPassword(passwordLength)
			if err != nil {
				return "", "", "", fmt.Errorf("failed to generate random password: %w", err)
			}
			if err := resetRolePermissionsWithPassword(ctx, tx, username, newPassword); err != nil {
				return "", "", "", err
			}
			primaryAction = "recovered_credentials"

			// Replaces any orphaned AWSPENDING version and stages the synchronized password
			pendingVersionID, prevCurrentVersionID, err = h.stagePendingSecret(ctx, userSecretARN, buildUserSecret(newPassword))
			if err != nil {
				return "", "", "", err
			}
		} else {
			if err := resetRolePermissions(ctx, tx, username); err != nil {
				return "", "", "", err
			}
			primaryAction = "permissions_reset"
		}
	}

	// Handle clone user: reset permissions and grant primary role inheritance ONLY if it already exists
	cloneExists, err := roleExists(ctx, tx, cloneUsername)
	if err != nil {
		return "", "", "", err
	}

	cloneAction = "not_found"
	if cloneExists {
		if err := resetRolePermissions(ctx, tx, cloneUsername); err != nil {
			return "", "", "", err
		}
		if err := grantRoleInheritance(ctx, tx, username, cloneUsername); err != nil {
			return "", "", "", err
		}
		cloneAction = "permissions_and_membership_reset"
	}

	// Commit DB transaction first
	if err := tx.Commit(ctx); err != nil {
		return "", "", "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	// Once committed, promote AWSPENDING -> AWSCURRENT
	if pendingVersionID != "" {
		// Clear pendingVersionID before promotion so the rollback defer doesn't strip AWSPENDING
		// if promotion partially succeeded or failed after DB commit.
		versionToPromote := pendingVersionID
		pendingVersionID = ""

		if err := h.promotePendingSecret(ctx, userSecretARN, versionToPromote, prevCurrentVersionID); err != nil {
			return "", "", "", fmt.Errorf("db transaction committed, but failed to activate pending secret version %s: %w", versionToPromote, err)
		}
		secretSync = "activated"
	}

	return primaryAction, cloneAction, secretSync, nil
}

// needsSecretRecovery returns true if UserSecretARN lacks a valid AWSCURRENT payload,
// has stale endpoint metadata, or has a leftover AWSPENDING stage from an incomplete prior run.
func (h *Handler) needsSecretRecovery(ctx context.Context, secretARN, expectedUsername, expectedHost string, expectedPort int) (bool, error) {
	desc, err := h.smClient.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
		SecretId: aws.String(secretARN),
	})
	if err != nil {
		return false, fmt.Errorf("failed to describe userSecretARN: %w", err)
	}

	hasCurrent := false
	for _, stages := range desc.VersionIdsToStages {
		for _, stage := range stages {
			if stage == stagePending {
				// Prior run left an unpromoted/uncleaned AWSPENDING version behind
				return true, nil
			}
			if stage == stageCurrent {
				hasCurrent = true
			}
		}
	}

	if !hasCurrent {
		return true, nil
	}

	currentOut, err := h.smClient.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId:     aws.String(secretARN),
		VersionStage: aws.String(stageCurrent),
	})
	if err != nil {
		return false, fmt.Errorf("failed to read %s from userSecretARN: %w", stageCurrent, err)
	}
	if currentOut.SecretString == nil {
		return true, nil
	}

	var creds RDSSecret
	if err := json.Unmarshal([]byte(*currentOut.SecretString), &creds); err != nil {
		return true, nil
	}

	return creds.Username != expectedUsername ||
		creds.Password == "" ||
		creds.Host != expectedHost ||
		creds.Port != expectedPort, nil
}

// stagePendingSecret inspects existing stages, clears any orphaned AWSPENDING label,
// and writes the new credentials exclusively under the AWSPENDING stage.
func (h *Handler) stagePendingSecret(ctx context.Context, secretARN string, creds RDSSecret) (string, string, error) {
	desc, err := h.smClient.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
		SecretId: aws.String(secretARN),
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to describe userSecretARN: %w", err)
	}

	var prevCurrentVersionID string
	for versionID, stages := range desc.VersionIdsToStages {
		for _, stage := range stages {
			switch stage {
			case stageCurrent:
				prevCurrentVersionID = versionID
			case stagePending:
				// Detach stale AWSPENDING version left behind by any hard crash
				if err := h.removePendingSecretVersion(ctx, secretARN, versionID); err != nil {
					return "", "", fmt.Errorf("failed to clear stale AWSPENDING version %s: %w", versionID, err)
				}
			}
		}
	}

	payloadBytes, err := json.Marshal(creds)
	if err != nil {
		return "", "", fmt.Errorf("failed to marshal user credentials JSON: %w", err)
	}

	newVersionID := uuid.NewString()
	_, err = h.smClient.PutSecretValue(ctx, &secretsmanager.PutSecretValueInput{
		SecretId:           aws.String(secretARN),
		ClientRequestToken: aws.String(newVersionID),
		SecretString:       aws.String(string(payloadBytes)),
		VersionStages:      []string{stagePending},
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to write pending secret value: %w", err)
	}

	return newVersionID, prevCurrentVersionID, nil
}

// promotePendingSecret moves AWSCURRENT to the new version and removes AWSPENDING.
func (h *Handler) promotePendingSecret(ctx context.Context, secretARN, newVersionID, prevCurrentVersionID string) error {
	updateCurrentInput := &secretsmanager.UpdateSecretVersionStageInput{
		SecretId:        aws.String(secretARN),
		VersionStage:    aws.String(stageCurrent),
		MoveToVersionId: aws.String(newVersionID),
	}
	if prevCurrentVersionID != "" && prevCurrentVersionID != newVersionID {
		updateCurrentInput.RemoveFromVersionId = aws.String(prevCurrentVersionID)
	}

	if _, err := h.smClient.UpdateSecretVersionStage(ctx, updateCurrentInput); err != nil {
		return fmt.Errorf("failed to move %s to version %s: %w", stageCurrent, newVersionID, err)
	}

	// Clean up the AWSPENDING label now that AWSCURRENT is active
	if err := h.removePendingSecretVersion(ctx, secretARN, newVersionID); err != nil {
		return fmt.Errorf("promoted %s, but failed to remove %s label: %w", stageCurrent, stagePending, err)
	}

	return nil
}

// removePendingSecretVersion strips the AWSPENDING staging label from a version.
// Secrets Manager automatically deletes versions with zero staging labels, leaving the secret itself intact.
func (h *Handler) removePendingSecretVersion(ctx context.Context, secretARN, versionID string) error {
	_, err := h.smClient.UpdateSecretVersionStage(ctx, &secretsmanager.UpdateSecretVersionStageInput{
		SecretId:            aws.String(secretARN),
		VersionStage:        aws.String(stagePending),
		RemoveFromVersionId: aws.String(versionID),
	})
	return err
}

func roleExists(ctx context.Context, tx pgx.Tx, roleName string) (bool, error) {
	var exists bool
	err := tx.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = $1)", roleName).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check existing role %s: %w", roleName, err)
	}
	return exists, nil
}

func resetRolePermissions(ctx context.Context, tx pgx.Tx, roleName string) error {
	quotedIdent := pgx.Identifier{roleName}.Sanitize()
	ddl := fmt.Sprintf(
		"ALTER ROLE %s WITH LOGIN INHERIT NOSUPERUSER CREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS",
		quotedIdent,
	)
	if _, err := tx.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("failed to reset permissions for role %s: %w", roleName, err)
	}
	return nil
}

func resetRolePermissionsWithPassword(ctx context.Context, tx pgx.Tx, roleName, password string) error {
	quotedIdent := pgx.Identifier{roleName}.Sanitize()
	ddl := fmt.Sprintf(
		"ALTER ROLE %s WITH LOGIN INHERIT NOSUPERUSER CREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '%s'",
		quotedIdent,
		password,
	)
	if _, err := tx.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("failed to reset permissions and password for role %s: %w", roleName, err)
	}
	return nil
}

func grantRoleInheritance(ctx context.Context, tx pgx.Tx, parentRole, memberRole string) error {
	quotedParent := pgx.Identifier{parentRole}.Sanitize()
	quotedMember := pgx.Identifier{memberRole}.Sanitize()
	ddl := fmt.Sprintf("GRANT %s TO %s", quotedParent, quotedMember)
	if _, err := tx.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("failed to grant role %s to %s: %w", parentRole, memberRole, err)
	}
	return nil
}

func generateAlphanumericPassword(length int) (string, error) {
	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(alphanumeric)))

	for i := 0; i < length; i++ {
		idx, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		result[i] = alphanumeric[idx.Int64()]
	}
	return string(result), nil
}

func main() {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		panic(fmt.Sprintf("unable to load AWS SDK config: %v", err))
	}

	h := &Handler{
		smClient: secretsmanager.NewFromConfig(cfg),
	}

	lambda.Start(h.HandleRequest)
}
