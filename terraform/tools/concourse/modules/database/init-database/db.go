package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (h *Handler) reconcileDatabaseUsers(
	ctx context.Context,
	conn *pgx.Conn,
	masterCreds RDSSecret,
	userSecretARN string,
	username string,
	cloneUsername string,
) (string, string, string, error) {
	var err error
	var pendingVersionID string

	tx, err := conn.Begin(ctx)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	// If the transaction fails after staging AWSPENDING, clean up the pending secret version.
	// Uses context.WithoutCancel so cleanup still completes if the request context timed out.
	defer func() {
		if err != nil && pendingVersionID != "" {
			cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			if cleanupErr := h.removePendingSecretVersion(cleanupCtx, userSecretARN, pendingVersionID); cleanupErr != nil {
				err = errors.Join(err, fmt.Errorf("failed to clean up pending secret version %s: %w", pendingVersionID, cleanupErr))
			}
		}
	}()

	// Acquire 64-bit advisory locks in deterministic order to avoid deadlocks across concurrent runs
	for _, lockKey := range []string{username, cloneUsername} {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", lockKey); err != nil {
			return "", "", "", fmt.Errorf("failed to acquire advisory lock for %s: %w", lockKey, err)
		}
	}

	passwordResult, err := setPassword(ctx, tx, h, masterCreds, username, userSecretARN)
	if err != nil {
		return "", "", "", err
	}

	pendingVersionID = passwordResult.PendingVersionID

	cloneAction, err := handleClone(ctx, tx, cloneUsername)
	if err != nil {
		return "", "", "", err
	}

	// Commit DB transaction first -- releases the above lock
	if err := tx.Commit(ctx); err != nil {
		return "", "", "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	secretSync, pendingVersionID, err := promoteSecretVersion(ctx, h, passwordResult.PendingVersionID, passwordResult.PrevCurrentVersionID, userSecretARN)
	if err != nil {
		return "", "", "", err
	}

	return passwordResult.PrimaryAction, cloneAction, secretSync, nil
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
		"ALTER ROLE %s WITH LOGIN NOSUPERUSER CREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS",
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
		"ALTER ROLE %s WITH LOGIN NOSUPERUSER CREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '%s'",
		quotedIdent,
		password,
	)
	if _, err := tx.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("failed to reset permissions and password for role %s: %w", roleName, err)
	}
	return nil
}

func buildUserSecret(username, password string, masterCreds RDSSecret) RDSSecret {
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

func setPassword(ctx context.Context, tx pgx.Tx, h *Handler, masterCreds RDSSecret, username, userSecretARN string) (*Password, error) {
	newPassword, err := generateAlphanumericPassword(passwordLength)
	if err != nil {
		return nil, fmt.Errorf("failed to generate random password: %w", err)
	}

	exists, err := roleExists(ctx, tx, username)
	if err != nil {
		return nil, err
	}

	if !exists {
		quotedIdent := pgx.Identifier{username}.Sanitize()
		ddl := fmt.Sprintf(
			"CREATE ROLE %s WITH LOGIN NOSUPERUSER CREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS PASSWORD '%s'",
			quotedIdent,
			newPassword,
		)

		if _, err := tx.Exec(ctx, ddl); err != nil {
			return nil, fmt.Errorf("failed to create role %s: %w", username, err)
		}

		// Stage secret as AWSPENDING while the DB transaction remains open
		pendingVersionID, prevCurrentVersionID, err := h.stagePendingSecret(ctx, userSecretARN, buildUserSecret(username, newPassword, masterCreds))
		if err != nil {
			return nil, err
		}

		return &Password{"created", pendingVersionID, prevCurrentVersionID}, nil
	}

	needsSecretSync, err := h.needsSecretRecovery(ctx, userSecretARN, username)
	if err != nil {
		return nil, err
	}

	if needsSecretSync {
		if err := resetRolePermissionsWithPassword(ctx, tx, username, newPassword); err != nil {
			return nil, err
		}

		// Replaces any orphaned AWSPENDING version and stages the synchronized password
		pendingVersionID, prevCurrentVersionID, err := h.stagePendingSecret(ctx, userSecretARN, buildUserSecret(username, newPassword, masterCreds))
		if err != nil {
			return nil, err
		}
		return &Password{"recovered_credentials", pendingVersionID, prevCurrentVersionID}, nil

	}

	if err := resetRolePermissions(ctx, tx, username); err != nil {
		return nil, err
	}

	return &Password{"permissions_reset", "", ""}, nil
}

func handleClone(ctx context.Context, tx pgx.Tx, cloneUsername string) (cloneAction string, err error) {
	// Handle clone user: reset permissions ONLY if it already exists
	cloneExists, err := roleExists(ctx, tx, cloneUsername)
	if err != nil {
		return "", err
	}

	cloneAction = "not_found"

	if cloneExists {
		if err := resetRolePermissions(ctx, tx, cloneUsername); err != nil {
			return "", err
		}
		cloneAction = "permissions_reset"
	}

	return cloneAction, nil
}
