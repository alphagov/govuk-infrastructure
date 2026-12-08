package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"sync"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

// --- In-Memory Fake Secrets Manager ---

type stageTransition struct {
	Action              string // "PUT", "UPDATE_STAGE"
	VersionID           string
	Stage               string
	RemovedFromVersion  string
	SnapshotStagesState map[string][]string
}

type fakeSecret struct {
	versions map[string]string   // versionID -> secretString
	stages   map[string][]string // versionID -> []stage
}

type fakeSecretsManager struct {
	mu          sync.Mutex
	secrets     map[string]*fakeSecret
	transitions map[string][]stageTransition // secretID -> ordered history
	putCalls    map[string]int
}

func newFakeSecretsManager() *fakeSecretsManager {
	return &fakeSecretsManager{
		secrets:     make(map[string]*fakeSecret),
		transitions: make(map[string][]stageTransition),
		putCalls:    make(map[string]int),
	}
}

func (f *fakeSecretsManager) seedSecret(arn, value string) {
	f.mu.Lock()
	defer f.mu.Unlock()

	s := &fakeSecret{
		versions: make(map[string]string),
		stages:   make(map[string][]string),
	}
	if value != "" {
		vID := uuid.NewString()
		s.versions[vID] = value
		s.stages[vID] = []string{stageCurrent}
	}
	f.secrets[arn] = s
	f.transitions[arn] = nil
	f.putCalls[arn] = 0
}

func (f *fakeSecretsManager) GetSecretValue(_ context.Context, params *secretsmanager.GetSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.GetSecretValueOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	arn := aws.ToString(params.SecretId)
	sec, ok := f.secrets[arn]
	if !ok {
		return nil, fmt.Errorf("ResourceNotFoundException: secret %s not found", arn)
	}

	targetStage := stageCurrent
	if params.VersionStage != nil {
		targetStage = aws.ToString(params.VersionStage)
	}

	for vID, stages := range sec.stages {
		for _, st := range stages {
			if st == targetStage {
				val := sec.versions[vID]
				return &secretsmanager.GetSecretValueOutput{
					ARN:           aws.String(arn),
					VersionId:     aws.String(vID),
					SecretString:  aws.String(val),
					VersionStages: append([]string(nil), stages...),
				}, nil
			}
		}
	}
	return nil, fmt.Errorf("ResourceNotFoundException: no version with stage %s for %s", targetStage, arn)
}

func (f *fakeSecretsManager) DescribeSecret(_ context.Context, params *secretsmanager.DescribeSecretInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.DescribeSecretOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	arn := aws.ToString(params.SecretId)
	sec, ok := f.secrets[arn]
	if !ok {
		return nil, fmt.Errorf("ResourceNotFoundException: secret %s not found", arn)
	}

	copied := copyStagesMap(sec.stages)
	return &secretsmanager.DescribeSecretOutput{
		ARN:                aws.String(arn),
		VersionIdsToStages: copied,
	}, nil
}

func (f *fakeSecretsManager) PutSecretValue(_ context.Context, params *secretsmanager.PutSecretValueInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.PutSecretValueOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	arn := aws.ToString(params.SecretId)
	sec, ok := f.secrets[arn]
	if !ok {
		return nil, fmt.Errorf("ResourceNotFoundException: secret %s not found", arn)
	}

	vID := aws.ToString(params.ClientRequestToken)
	if vID == "" {
		vID = uuid.NewString()
	}

	stages := params.VersionStages
	if len(stages) == 0 {
		stages = []string{stageCurrent}
	}

	// Detach requested stages from any older versions (matches AWS Secrets Manager behavior)
	for _, newStage := range stages {
		for existingVID, existingStages := range sec.stages {
			sec.stages[existingVID] = removeString(existingStages, newStage)
		}
	}

	sec.versions[vID] = aws.ToString(params.SecretString)
	sec.stages[vID] = append([]string(nil), stages...)
	f.putCalls[arn]++

	for _, st := range stages {
		f.transitions[arn] = append(f.transitions[arn], stageTransition{
			Action:              "PUT",
			VersionID:           vID,
			Stage:               st,
			SnapshotStagesState: copyStagesMap(sec.stages),
		})
	}

	return &secretsmanager.PutSecretValueOutput{
		ARN:           aws.String(arn),
		VersionId:     aws.String(vID),
		VersionStages: append([]string(nil), stages...),
	}, nil
}

func (f *fakeSecretsManager) UpdateSecretVersionStage(_ context.Context, params *secretsmanager.UpdateSecretVersionStageInput, _ ...func(*secretsmanager.Options)) (*secretsmanager.UpdateSecretVersionStageOutput, error) {
	f.mu.Lock()
	defer f.mu.Unlock()

	arn := aws.ToString(params.SecretId)
	sec, ok := f.secrets[arn]
	if !ok {
		return nil, fmt.Errorf("ResourceNotFoundException: secret %s not found", arn)
	}

	stage := aws.ToString(params.VersionStage)
	removeFrom := aws.ToString(params.RemoveFromVersionId)
	moveTo := aws.ToString(params.MoveToVersionId)

	if removeFrom != "" {
		sec.stages[removeFrom] = removeString(sec.stages[removeFrom], stage)
		if len(sec.stages[removeFrom]) == 0 {
			delete(sec.stages, removeFrom)
		}
	}

	if moveTo != "" {
		if !containsString(sec.stages[moveTo], stage) {
			sec.stages[moveTo] = append(sec.stages[moveTo], stage)
		}
	}

	f.transitions[arn] = append(f.transitions[arn], stageTransition{
		Action:              "UPDATE_STAGE",
		VersionID:           moveTo,
		Stage:               stage,
		RemovedFromVersion:  removeFrom,
		SnapshotStagesState: copyStagesMap(sec.stages),
	})

	return &secretsmanager.UpdateSecretVersionStageOutput{
		ARN: aws.String(arn),
	}, nil
}

func copyStagesMap(src map[string][]string) map[string][]string {
	dst := make(map[string][]string, len(src))
	for k, v := range src {
		if len(v) > 0 {
			dst[k] = append([]string(nil), v...)
		}
	}
	return dst
}

func removeString(slice []string, target string) []string {
	var out []string
	for _, s := range slice {
		if s != target {
			out = append(out, s)
		}
	}
	return out
}

func containsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

// --- Integration Suite ---

type rolePermissions struct {
	CanLogin   bool
	Superuser  bool
	CreateDB   bool
	CreateRole bool
}

var _ = Describe("Lambda Handler PostgreSQL Provisioning", Ordered, func() {
	const (
		masterSecretARN = "arn:aws:secretsmanager:eu-west-2:123456789012:secret:rds-master"
		userSecretARN   = "arn:aws:secretsmanager:eu-west-2:123456789012:secret:concourse-user"
		masterUser      = "postgres"
		masterPassword  = "test-master-pass"
		masterDB        = "postgres"
	)

	var (
		ctx         context.Context
		pgContainer *postgres.PostgresContainer
		dbHost      string
		dbPort      int
		adminConn   *pgx.Conn
		fakeSM      *fakeSecretsManager
		handler     *Handler
	)

	connectAs := func(username, password string) (*pgx.Conn, error) {
		u := &url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(username, password),
			Host:     fmt.Sprintf("%s:%d", dbHost, dbPort),
			Path:     masterDB,
			RawQuery: "sslmode=disable",
		}
		return pgx.Connect(ctx, u.String())
	}

	getRolePermissions := func(roleName string) rolePermissions {
		var perms rolePermissions
		err := adminConn.QueryRow(ctx, `
			SELECT rolcanlogin, rolsuper, rolcreatedb, rolcreaterole
			FROM pg_catalog.pg_roles
			WHERE rolname = $1
		`, roleName).Scan(&perms.CanLogin, &perms.Superuser, &perms.CreateDB, &perms.CreateRole)
		ExpectWithOffset(1, err).NotTo(HaveOccurred())
		return perms
	}

	BeforeAll(func() {
		ctx = context.Background()

		var err error
		pgContainer, err = postgres.Run(
			ctx,
			"postgres:16-alpine",
			postgres.WithDatabase(masterDB),
			postgres.WithUsername(masterUser),
			postgres.WithPassword(masterPassword),
			testcontainers.WithWaitStrategy(
				wait.ForLog("database system is ready to accept connections").
					WithOccurrence(2).
					WithStartupTimeout(30*time.Second),
			),
		)
		Expect(err).NotTo(HaveOccurred())

		dbHost, err = pgContainer.Host(ctx)
		Expect(err).NotTo(HaveOccurred())

		mappedPort, err := pgContainer.MappedPort(ctx, "5432/tcp")
		Expect(err).NotTo(HaveOccurred())
		dbPort, err = strconv.Atoi(mappedPort.Port())
		Expect(err).NotTo(HaveOccurred())

		adminConn, err = connectAs(masterUser, masterPassword)
		Expect(err).NotTo(HaveOccurred())
	})

	AfterAll(func() {
		if adminConn != nil {
			_ = adminConn.Close(ctx)
		}
		if pgContainer != nil {
			Expect(pgContainer.Terminate(ctx)).To(Succeed())
		}
	})

	BeforeEach(func() {
		// Drop target roles cleanly before every spec
		for _, role := range []string{targetUsername, targetUsername + cloneSuffix} {
			quoted := pgx.Identifier{role}.Sanitize()
			_, err := adminConn.Exec(ctx, fmt.Sprintf("DROP ROLE IF EXISTS %s", quoted))
			Expect(err).NotTo(HaveOccurred())
		}

		// Seed fake Secrets Manager with master credentials
		fakeSM = newFakeSecretsManager()
		masterPayload, err := json.Marshal(RDSSecret{
			Engine:   "postgres",
			Username: masterUser,
			Password: masterPassword,
			Host:     dbHost,
			Port:     dbPort,
			DBName:   masterDB,
		})
		Expect(err).NotTo(HaveOccurred())
		fakeSM.seedSecret(masterSecretARN, string(masterPayload))

		handler = &Handler{
			smClient: fakeSM,
			sslMode:  "disable",
		}
	})

	Context("when the concourse-user role does not exist", func() {
		BeforeEach(func() {
			// Seed an empty UserSecretARN resource (exists in AWS, no current value yet)
			fakeSM.seedSecret(userSecretARN, "")
		})

		It("creates the user with a valid 32-char alphanumeric password and transitions the secret from pending to current", func() {
			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("created"))
			Expect(resp.CloneStatus).To(Equal("not_found"))
			Expect(resp.UserSecretSync).To(Equal("activated"))

			// 1. Verify secret value was first staged as AWSPENDING, then promoted to AWSCURRENT
			transitions := fakeSM.transitions[userSecretARN]
			Expect(transitions).To(HaveLen(3))

			// Step 1: PutSecretValue writes ONLY AWSPENDING (no AWSCURRENT yet)
			stagedVersionID := transitions[0].VersionID
			Expect(transitions[0].Action).To(Equal("PUT"))
			Expect(transitions[0].Stage).To(Equal("AWSPENDING"))
			Expect(transitions[0].SnapshotStagesState[stagedVersionID]).To(ConsistOf("AWSPENDING"))

			// Step 2: UpdateSecretVersionStage attaches AWSCURRENT to that version
			Expect(transitions[1].Action).To(Equal("UPDATE_STAGE"))
			Expect(transitions[1].Stage).To(Equal("AWSCURRENT"))
			Expect(transitions[1].VersionID).To(Equal(stagedVersionID))

			// Step 3: UpdateSecretVersionStage strips AWSPENDING, leaving only AWSCURRENT
			Expect(transitions[2].Action).To(Equal("UPDATE_STAGE"))
			Expect(transitions[2].Stage).To(Equal("AWSPENDING"))
			Expect(transitions[2].RemovedFromVersion).To(Equal(stagedVersionID))
			Expect(transitions[2].SnapshotStagesState[stagedVersionID]).To(ConsistOf("AWSCURRENT"))

			// 2. Fetch the active AWSCURRENT secret and verify password & live DB login
			secOut, err := fakeSM.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
				SecretId: aws.String(userSecretARN),
			})
			Expect(err).NotTo(HaveOccurred())

			var storedCreds RDSSecret
			Expect(json.Unmarshal([]byte(*secOut.SecretString), &storedCreds)).To(Succeed())
			Expect(storedCreds.Username).To(Equal("concourse-user"))
			Expect(storedCreds.Password).To(MatchRegexp(`^[a-zA-Z0-9]{32}$`))

			// Verify concourse-user has permissive flags and can actually authenticate with the password
			Expect(getRolePermissions("concourse-user")).To(Equal(rolePermissions{
				CanLogin:   true,
				Superuser:  true,
				CreateDB:   true,
				CreateRole: true,
			}))

			userConn, err := connectAs(storedCreds.Username, storedCreds.Password)
			Expect(err).NotTo(HaveOccurred())
			Expect(userConn.Close(ctx)).To(Succeed())
		})
	})

	Context("when the concourse-user role already exists", func() {
		const (
			existingPrimaryPassword = "existing-primary-password-keep-me"
			existingClonePassword   = "existing-clone-password-keep-me"
			initialSecretJSON       = `{"username":"concourse-user","password":"original-secret-value"}`
		)

		BeforeEach(func() {
			// Seed UserSecretARN with an existing active value that must remain untouched
			fakeSM.seedSecret(userSecretARN, initialSecretJSON)

			// Pre-create concourse-user with stripped-down permissions (NOSUPERUSER NOCREATEDB NOCREATEROLE)
			quotedPrimary := pgx.Identifier{targetUsername}.Sanitize()
			_, err := adminConn.Exec(ctx, fmt.Sprintf(
				"CREATE ROLE %s WITH LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD '%s'",
				quotedPrimary, existingPrimaryPassword,
			))
			Expect(err).NotTo(HaveOccurred())
		})

		It("resets concourse-user permissions, leaves its password untouched, and does not modify the secret", func() {
			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("permissions_reset"))
			Expect(resp.CloneStatus).To(Equal("not_found"))
			Expect(resp.UserSecretSync).To(Equal("unchanged"))

			// Permissions upgraded to permissive
			Expect(getRolePermissions("concourse-user")).To(Equal(rolePermissions{
				CanLogin:   true,
				Superuser:  true,
				CreateDB:   true,
				CreateRole: true,
			}))

			// Existing password still authenticates
			userConn, err := connectAs(targetUsername, existingPrimaryPassword)
			Expect(err).NotTo(HaveOccurred())
			Expect(userConn.Close(ctx)).To(Succeed())

			// Secret value and version stages were never touched
			Expect(fakeSM.putCalls[userSecretARN]).To(Equal(0))
			Expect(fakeSM.transitions[userSecretARN]).To(BeEmpty())

			secOut, err := fakeSM.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
				SecretId: aws.String(userSecretARN),
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(*secOut.SecretString).To(Equal(initialSecretJSON))
		})

		It("also resets concourse-user_clone permissions and leaves its password untouched when the _clone role exists", func() {
			cloneRole := targetUsername + cloneSuffix
			quotedClone := pgx.Identifier{cloneRole}.Sanitize()

			// Pre-create _clone role with stripped-down permissions (even NOLOGIN to prove LOGIN is restored)
			_, err := adminConn.Exec(ctx, fmt.Sprintf(
				"CREATE ROLE %s WITH NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE PASSWORD '%s'",
				quotedClone, existingClonePassword,
			))
			Expect(err).NotTo(HaveOccurred())

			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("permissions_reset"))
			Expect(resp.CloneStatus).To(Equal("permissions_reset"))
			Expect(resp.UserSecretSync).To(Equal("unchanged"))

			// Both primary and _clone roles now have full permissive privileges
			expectedPerms := rolePermissions{
				CanLogin:   true,
				Superuser:  true,
				CreateDB:   true,
				CreateRole: true,
			}
			Expect(getRolePermissions(targetUsername)).To(Equal(expectedPerms))
			Expect(getRolePermissions(cloneRole)).To(Equal(expectedPerms))

			// Both original passwords still authenticate against the live container
			primaryConn, err := connectAs(targetUsername, existingPrimaryPassword)
			Expect(err).NotTo(HaveOccurred())
			Expect(primaryConn.Close(ctx)).To(Succeed())

			cloneConn, err := connectAs(cloneRole, existingClonePassword)
			Expect(err).NotTo(HaveOccurred())
			Expect(cloneConn.Close(ctx)).To(Succeed())

			// UserSecretARN remained untouched
			Expect(fakeSM.putCalls[userSecretARN]).To(Equal(0))
			Expect(fakeSM.transitions[userSecretARN]).To(BeEmpty())

			secOut, err := fakeSM.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
				SecretId: aws.String(userSecretARN),
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(*secOut.SecretString).To(Equal(initialSecretJSON))
		})
	})
})
