package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

const ROLE_PERMISSIONS = "LOGIN NOSUPERUSER CREATEDB NOCREATEROLE NOREPLICATION NOBYPASSRLS"

func (h *Handler) reconcileDatabaseUsers(ctx context.Context, conn *pgx.Conn, masterCreds RDSSecret, userSecretARN string, username string) (string, string, error) {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return "", "", fmt.Errorf("failed to start transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	// Acquire 64-bit advisory locks in deterministic order to avoid deadlocks across concurrent runs
	// It will be released when the transaction ends
	fmt.Println("acquiring lock in database")
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", username); err != nil {
		return "", "", fmt.Errorf("failed to acquire advisory lock for %s: %w", username, err)
	}

	fmt.Printf("checking for existence of role %s\n", username)
	roleExists, err := roleExists(ctx, tx, username)
	if err != nil {
		return "", "", fmt.Errorf("failed checking for the existence of the role: %w", err)
	}

	if roleExists {
		fmt.Printf("role %s already exists; idempotently setting permissions %s\n", username, ROLE_PERMISSIONS)
		if err := resetRolePermissions(ctx, tx, username); err != nil {
			return "", "", err
		}

		err = tx.Commit(ctx)
		if err != nil {
			return "db_transaction_failed", "unchanged", fmt.Errorf("failed to commit role changes: %w", err)
		}

		return "permissions_reset", "unchanged", nil
	} else {
		newPassword, err := generateAlphanumericPassword(passwordLength)
		if err != nil {
			return "", "", fmt.Errorf("failed to generate random password: %w", err)
		}

		fmt.Printf("staging pending secret version for %s\n", userSecretARN)
		newPendingSecretVersion, currentActiveSecretVersion, err := h.stagePendingSecret(ctx, userSecretARN, buildUserSecret(username, newPassword, masterCreds))
		if err != nil {
			return "", "", fmt.Errorf("failed to stage pending secret version: %w", err)
		}

		fmt.Printf("role %s did not exist; creating role with random password\n", username)
		quotedIdent := pgx.Identifier{username}.Sanitize()
		ddl := fmt.Sprintf(
			"CREATE ROLE %s WITH %s PASSWORD '%s'",
			quotedIdent,
			ROLE_PERMISSIONS,
			newPassword,
		)

		if _, err := tx.Exec(ctx, ddl); err != nil {
			return "", "", fmt.Errorf("failed to create role %s: %w", username, err)
		}

		err = tx.Commit(ctx)
		if err != nil {
			fmt.Printf("removing pending stage from secret version %s for %s\n", newPendingSecretVersion, userSecretARN)
			err = h.removePendingSecretVersion(ctx, userSecretARN, newPendingSecretVersion)
			if err != nil {
				return "", "", fmt.Errorf("failed to remove pending secret version %s for %s: %w", newPendingSecretVersion, userSecretARN, err)
			}

			return "db_transaction_failed", "unchanged", fmt.Errorf("failed to commit role changes: %w", err)
		}

		fmt.Printf("promoting pending secret version %s for %s", newPendingSecretVersion, userSecretARN)
		// same version means its just one version
		if newPendingSecretVersion == currentActiveSecretVersion {
			fmt.Println("only one secret version exists; removing pending label from it")
			err = h.removePendingSecretVersion(ctx, userSecretARN, newPendingSecretVersion)
			if err != nil {
				return "", "", fmt.Errorf("failed to remove pending secret version %s for %s: %w", newPendingSecretVersion, userSecretARN, err)
			}

			return "created", "activated", nil
		} else {
			fmt.Printf("promoting secret version %s for %s to active secret\n", newPendingSecretVersion, userSecretARN)
			err = h.promotePendingSecret(ctx, userSecretARN, newPendingSecretVersion, currentActiveSecretVersion)
			if err != nil {
				return "", "", fmt.Errorf("failed to promote secret version %s for %s: %w", newPendingSecretVersion, userSecretARN, err)
			}

			return "created", "activated", nil
		}
	}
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
		"ALTER ROLE %s WITH %s",
		quotedIdent,
		ROLE_PERMISSIONS,
	)
	if _, err := tx.Exec(ctx, ddl); err != nil {
		return fmt.Errorf("failed to reset permissions for role %s: %w", roleName, err)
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
