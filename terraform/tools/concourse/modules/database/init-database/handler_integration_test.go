package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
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

func (f *fakeSecretsManager) seedPendingVersion(arn, value string) string {
	f.mu.Lock()
	defer f.mu.Unlock()

	sec, ok := f.secrets[arn]
	if !ok {
		sec = &fakeSecret{
			versions: make(map[string]string),
			stages:   make(map[string][]string),
		}
		f.secrets[arn] = sec
	}

	vID := uuid.NewString()
	sec.versions[vID] = value
	sec.stages[vID] = []string{stagePending}
	return vID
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
	CanLogin    bool
	Inherit     bool
	Superuser   bool
	CreateDB    bool
	CreateRole  bool
	Replication bool
	BypassRLS   bool
}

var _ = Describe("Lambda Handler PostgreSQL Provisioning", Ordered, func() {
	const (
		masterSecretARN = "arn:aws:secretsmanager:eu-west-2:123456789012:secret:rds-master"
		userSecretARN   = "arn:aws:secretsmanager:eu-west-2:123456789012:secret:concourse-user"
		masterUser      = "postgres"
		masterPassword  = "test-master-pass"
		masterDB        = "postgres"
		testManagedDB   = "concourse_test_db"
	)

	expectedManagedPerms := rolePermissions{
		CanLogin:    true,
		Inherit:     true,
		Superuser:   false,
		CreateDB:    true,
		CreateRole:  false,
		Replication: false,
		BypassRLS:   false,
	}

	var (
		ctx         context.Context
		pgContainer *postgres.PostgresContainer
		dbHost      string
		dbPort      int
		adminConn   *pgx.Conn
		fakeSM      *fakeSecretsManager
		handler     *Handler
	)

	connectAsDB := func(dbName, username, password string) (*pgx.Conn, error) {
		u := &url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(username, password),
			Host:     net.JoinHostPort(dbHost, strconv.Itoa(dbPort)),
			Path:     dbName,
			RawQuery: "sslmode=disable",
		}
		return pgx.Connect(ctx, u.String())
	}

	connectAs := func(username, password string) (*pgx.Conn, error) {
		return connectAsDB(masterDB, username, password)
	}

	getRolePermissions := func(roleName string) rolePermissions {
		var perms rolePermissions
		err := adminConn.QueryRow(ctx, `
			SELECT rolcanlogin, rolinherit, rolsuper, rolcreatedb, rolcreaterole, rolreplication, rolbypassrls
			FROM pg_catalog.pg_roles
			WHERE rolname = $1
		`, roleName).Scan(
			&perms.CanLogin,
			&perms.Inherit,
			&perms.Superuser,
			&perms.CreateDB,
			&perms.CreateRole,
			&perms.Replication,
			&perms.BypassRLS,
		)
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
		// Drop any database owned by target roles before dropping the roles themselves
		_, err := adminConn.Exec(ctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s", pgx.Identifier{testManagedDB}.Sanitize()))
		Expect(err).NotTo(HaveOccurred())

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

	Context("Event JSON deserialization", func() {
		It("accepts both PascalCase UserSecretARN and camelCase userSecretARN", func() {
			var pascalEvent Event
			Expect(json.Unmarshal([]byte(`{"masterSecretARN":"arn:m","UserSecretARN":"arn:u1"}`), &pascalEvent)).To(Succeed())
			Expect(pascalEvent.MasterSecretARN).To(Equal("arn:m"))
			Expect(pascalEvent.UserSecretARN).To(Equal("arn:u1"))

			var camelEvent Event
			Expect(json.Unmarshal([]byte(`{"masterSecretARN":"arn:m","userSecretARN":"arn:u2"}`), &camelEvent)).To(Succeed())
			Expect(camelEvent.MasterSecretARN).To(Equal("arn:m"))
			Expect(camelEvent.UserSecretARN).To(Equal("arn:u2"))
		})
	})

	Context("when the concourse-user role does not exist", func() {
		BeforeEach(func() {
			// Seed an empty UserSecretARN resource (exists in AWS, no current value yet)
			fakeSM.seedSecret(userSecretARN, "")
		})

		It("creates the user with least-privilege database management attributes and transitions the secret from pending to current", func() {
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

			// 2. Fetch the active AWSCURRENT secret and verify password & metadata
			secOut, err := fakeSM.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
				SecretId: aws.String(userSecretARN),
			})
			Expect(err).NotTo(HaveOccurred())

			var storedCreds RDSSecret
			Expect(json.Unmarshal([]byte(*secOut.SecretString), &storedCreds)).To(Succeed())
			Expect(storedCreds.Username).To(Equal("concourse-user"))
			Expect(storedCreds.Password).To(MatchRegexp(`^[a-zA-Z0-9]{32}$`))
			Expect(storedCreds.Host).To(Equal(dbHost))
			Expect(storedCreds.Port).To(Equal(dbPort))

			// 3. Verify concourse-user has least-privilege flags (CREATEDB, NOSUPERUSER, NOCREATEROLE)
			Expect(getRolePermissions("concourse-user")).To(Equal(expectedManagedPerms))

			// 4. Verify concourse-user can authenticate, create a database, and cannot create roles
			userConn, err := connectAs(storedCreds.Username, storedCreds.Password)
			Expect(err).NotTo(HaveOccurred())
			defer userConn.Close(ctx)

			_, err = userConn.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s", pgx.Identifier{testManagedDB}.Sanitize()))
			Expect(err).NotTo(HaveOccurred())

			_, err = userConn.Exec(ctx, "CREATE ROLE unauthorized_role")
			Expect(err).To(HaveOccurred())
		})
	})

	Context("when the concourse-user role already exists", func() {
		const (
			existingPrimaryPassword = "existing-primary-password-keep-me"
			existingClonePassword   = "existing-clone-password-keep-me"
		)

		var initialSecretJSON string

		BeforeEach(func() {
			// Seed UserSecretARN with a valid active secret matching the current cluster endpoint
			initialBytes, err := json.Marshal(RDSSecret{
				Engine:   "postgres",
				Username: targetUsername,
				Password: existingPrimaryPassword,
				Host:     dbHost,
				Port:     dbPort,
				DBName:   masterDB,
			})
			Expect(err).NotTo(HaveOccurred())
			initialSecretJSON = string(initialBytes)
			fakeSM.seedSecret(userSecretARN, initialSecretJSON)

			// Pre-create concourse-user with drifted permissions (SUPERUSER, CREATEROLE, NOCREATEDB, NOINHERIT)
			quotedPrimary := pgx.Identifier{targetUsername}.Sanitize()
			_, err = adminConn.Exec(ctx, fmt.Sprintf(
				"CREATE ROLE %s WITH LOGIN NOINHERIT SUPERUSER NOCREATEDB CREATEROLE PASSWORD '%s'",
				quotedPrimary, existingPrimaryPassword,
			))
			Expect(err).NotTo(HaveOccurred())
		})

		It("resets concourse-user permissions, leaves its password untouched, and does not modify a healthy secret", func() {
			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("permissions_reset"))
			Expect(resp.CloneStatus).To(Equal("not_found"))
			Expect(resp.UserSecretSync).To(Equal("unchanged"))

			// Permissions reconciled to least-privilege CREATEDB without SUPERUSER/CREATEROLE
			Expect(getRolePermissions(targetUsername)).To(Equal(expectedManagedPerms))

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

		It("grants concourse-user role inheritance to concourse-user_clone so _clone has identical privileges over owned databases and tables", func() {
			cloneRole := targetUsername + cloneSuffix
			quotedClone := pgx.Identifier{cloneRole}.Sanitize()

			// Pre-create _clone role with stripped/drifted permissions (NOLOGIN, NOINHERIT, SUPERUSER, NOCREATEDB)
			_, err := adminConn.Exec(ctx, fmt.Sprintf(
				"CREATE ROLE %s WITH NOLOGIN NOINHERIT SUPERUSER NOCREATEDB CREATEROLE PASSWORD '%s'",
				quotedClone, existingClonePassword,
			))
			Expect(err).NotTo(HaveOccurred())

			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("permissions_reset"))
			Expect(resp.CloneStatus).To(Equal("permissions_and_membership_reset"))
			Expect(resp.UserSecretSync).To(Equal("unchanged"))

			// Both primary and _clone roles have identical least-privilege attributes
			Expect(getRolePermissions(targetUsername)).To(Equal(expectedManagedPerms))
			Expect(getRolePermissions(cloneRole)).To(Equal(expectedManagedPerms))

			// Create a database and table owned by concourse-user
			primaryConn, err := connectAs(targetUsername, existingPrimaryPassword)
			Expect(err).NotTo(HaveOccurred())
			_, err = primaryConn.Exec(ctx, fmt.Sprintf("CREATE DATABASE %s", pgx.Identifier{testManagedDB}.Sanitize()))
			Expect(err).NotTo(HaveOccurred())
			Expect(primaryConn.Close(ctx)).To(Succeed())

			primaryDBConn, err := connectAsDB(testManagedDB, targetUsername, existingPrimaryPassword)
			Expect(err).NotTo(HaveOccurred())
			_, err = primaryDBConn.Exec(ctx, `
				CREATE TABLE pipelines (id SERIAL PRIMARY KEY, name TEXT NOT NULL);
				INSERT INTO pipelines (name) VALUES ('build-pipeline');
			`)
			Expect(err).NotTo(HaveOccurred())
			Expect(primaryDBConn.Close(ctx)).To(Succeed())

			// Connect as concourse-user_clone and verify full DML + DDL ownership privileges on concourse-user's table
			cloneDBConn, err := connectAsDB(testManagedDB, cloneRole, existingClonePassword)
			Expect(err).NotTo(HaveOccurred())
			defer cloneDBConn.Close(ctx)

			var pipelineName string
			Expect(cloneDBConn.QueryRow(ctx, "SELECT name FROM pipelines WHERE id = 1").Scan(&pipelineName)).To(Succeed())
			Expect(pipelineName).To(Equal("build-pipeline"))

			_, err = cloneDBConn.Exec(ctx, "INSERT INTO pipelines (name) VALUES ('deploy-pipeline')")
			Expect(err).NotTo(HaveOccurred())

			_, err = cloneDBConn.Exec(ctx, "ALTER TABLE pipelines ADD COLUMN active BOOLEAN DEFAULT true")
			Expect(err).NotTo(HaveOccurred())

			_, err = cloneDBConn.Exec(ctx, "DROP TABLE pipelines")
			Expect(err).NotTo(HaveOccurred())

			// UserSecretARN remained untouched
			Expect(fakeSM.putCalls[userSecretARN]).To(Equal(0))
			Expect(fakeSM.transitions[userSecretARN]).To(BeEmpty())
		})

		It("recovers credentials when UserSecretARN has an orphaned AWSPENDING version from an interrupted run", func() {
			// Simulate a prior run that committed the role but crashed before promoting AWSPENDING
			stalePendingID := fakeSM.seedPendingVersion(userSecretARN, `{"username":"concourse-user","password":"orphaned-pending-password"}`)

			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("recovered_credentials"))
			Expect(resp.UserSecretSync).To(Equal("activated"))

			// Verify no AWSPENDING label remains and AWSCURRENT holds a new valid password
			desc, err := fakeSM.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
				SecretId: aws.String(userSecretARN),
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(desc.VersionIdsToStages).NotTo(HaveKey(stalePendingID))
			for _, stages := range desc.VersionIdsToStages {
				Expect(stages).NotTo(ContainElement("AWSPENDING"))
			}

			secOut, err := fakeSM.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
				SecretId: aws.String(userSecretARN),
			})
			Expect(err).NotTo(HaveOccurred())

			var recoveredCreds RDSSecret
			Expect(json.Unmarshal([]byte(*secOut.SecretString), &recoveredCreds)).To(Succeed())
			Expect(recoveredCreds.Password).To(MatchRegexp(`^[a-zA-Z0-9]{32}$`))
			Expect(recoveredCreds.Password).NotTo(Equal(existingPrimaryPassword))

			// Verify the database role password was updated to match the recovered secret
			recoveredConn, err := connectAs(targetUsername, recoveredCreds.Password)
			Expect(err).NotTo(HaveOccurred())
			Expect(recoveredConn.Close(ctx)).To(Succeed())
		})

		It("recovers and updates UserSecretARN when the stored endpoint host/port is stale", func() {
			staleHostPayload, err := json.Marshal(RDSSecret{
				Engine:   "postgres",
				Username: targetUsername,
				Password: existingPrimaryPassword,
				Host:     "old-cluster.cluster-abc123.eu-west-2.rds.amazonaws.com",
				Port:     dbPort,
				DBName:   masterDB,
			})
			Expect(err).NotTo(HaveOccurred())
			fakeSM.seedSecret(userSecretARN, string(staleHostPayload))

			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("recovered_credentials"))
			Expect(resp.UserSecretSync).To(Equal("activated"))

			secOut, err := fakeSM.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
				SecretId: aws.String(userSecretARN),
			})
			Expect(err).NotTo(HaveOccurred())

			var updatedCreds RDSSecret
			Expect(json.Unmarshal([]byte(*secOut.SecretString), &updatedCreds)).To(Succeed())
			Expect(updatedCreds.Host).To(Equal(dbHost))
			Expect(updatedCreds.Port).To(Equal(dbPort))

			conn, err := connectAs(targetUsername, updatedCreds.Password)
			Expect(err).NotTo(HaveOccurred())
			Expect(conn.Close(ctx)).To(Succeed())
		})
	})
})
