package main

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net"
	"net/url"
	"strconv"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/jackc/pgx/v5"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
)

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
		// The master credentials secret from RDS contains only the username and password
		fakeSM = newFakeSecretsManager()
		masterPayload, err := json.Marshal(RDSSecret{
			Engine:   "",
			Username: masterUser,
			Password: masterPassword,
			Host:     "",
			Port:     0,
			DBName:   "",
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

		It("creates the user with least-privilege database management attributes and transitions the secret from pending to current", func() {
			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
				DatabaseHost:    dbHost,
				DatabasePort:    dbPort,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("created"))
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
			Expect(transitions[1].RemovedFromVersion).To(BeEmpty())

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

		Context("and a existing secret version is current", func() {
			var existingVersionId string
			BeforeEach(func() {
				existingSecretVersion, err := json.Marshal(RDSSecret{
					Engine:   "postgres",
					Username: "concourse-user",
					Password: masterPassword,
					Host:     dbHost,
					Port:     dbPort,
					DBName:   "postgres",
				})
				Expect(err).NotTo(HaveOccurred())
				existingVersionId = fakeSM.seedSecret(userSecretARN, string(existingSecretVersion))
			})

			It("creates a new secret version and moves the current label to that", func() {
				resp, err := handler.HandleRequest(ctx, Event{
					MasterSecretARN: masterSecretARN,
					UserSecretARN:   userSecretARN,
					DatabaseHost:    dbHost,
					DatabasePort:    dbPort,
				})
				Expect(err).NotTo(HaveOccurred())
				Expect(resp.Status).To(Equal("created"))
				Expect(resp.UserSecretSync).To(Equal("activated"))

				secretVersions := maps.Keys(fakeSM.secrets[userSecretARN].versions)
				newSecretVersionId := ""
				for vId := range secretVersions {
					if vId != existingVersionId {
						newSecretVersionId = vId
						break
					}
				}

				transitions := fakeSM.transitions[userSecretARN]
				Expect(transitions).To(HaveLen(3))

				Expect(transitions[0].Action).To(Equal("PUT"))
				Expect(transitions[0].Stage).To(Equal("AWSPENDING"))
				Expect(transitions[1].VersionID).To(Equal(newSecretVersionId))

				Expect(transitions[1].Action).To(Equal("UPDATE_STAGE"))
				Expect(transitions[1].Stage).To(Equal("AWSCURRENT"))
				Expect(transitions[1].VersionID).To(Equal(newSecretVersionId))
				Expect(transitions[1].RemovedFromVersion).To(ContainSubstring(existingVersionId))

				Expect(transitions[2].Action).To(Equal("UPDATE_STAGE"))
				Expect(transitions[2].Stage).To(Equal("AWSPENDING"))
				Expect(transitions[2].RemovedFromVersion).To(ContainSubstring(newSecretVersionId))
			})
		})
	})

	Context("when the concourse-user role already exists", func() {
		const (
			existingPrimaryPassword = "existing-primary-password-keep-me"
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

			// Pre-create concourse-user with drifted permissions (SUPERUSER, CREATEROLE, NOCREATEDB)
			quotedPrimary := pgx.Identifier{targetUsername}.Sanitize()
			_, err = adminConn.Exec(ctx, fmt.Sprintf(
				"CREATE ROLE %s WITH LOGIN SUPERUSER NOCREATEDB CREATEROLE PASSWORD '%s'",
				quotedPrimary, existingPrimaryPassword,
			))
			Expect(err).NotTo(HaveOccurred())
		})

		It("resets concourse-user permissions, leaves its password untouched, and does not modify a healthy secret", func() {
			resp, err := handler.HandleRequest(ctx, Event{
				MasterSecretARN: masterSecretARN,
				UserSecretARN:   userSecretARN,
				DatabaseHost:    dbHost,
				DatabasePort:    dbPort,
			})
			Expect(err).NotTo(HaveOccurred())
			Expect(resp.Status).To(Equal("permissions_reset"))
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
	})
})
