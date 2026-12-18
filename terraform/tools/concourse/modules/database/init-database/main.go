package main

import (
	"context"
	"fmt"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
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

func (h *Handler) HandleRequest(ctx context.Context, event Event) (*Response, error) {
	// 1. Fetch master credentials from Secrets Manager
	connURL, masterCreds, err := fetchMasterCredsFromSM(ctx, event, h)
	if err != nil {
		return nil, fmt.Errorf("failed initialise required values: %w", err)
	}

	// 2. Connect to PostgreSQL
	conn, err := pgx.Connect(ctx, connURL.String())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to postgres: %w", err)
	}
	defer conn.Close(ctx)

	// 3. Reconcile users and manage staged secret lifecycle
	cloneUsername := targetUsername + cloneSuffix
	status, cloneStatus, secretSync, err := h.reconcileDatabaseUsers(
		ctx,
		conn,
		*masterCreds,
		event.UserSecretARN,
		targetUsername,
		cloneUsername,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to reconcile database users: %w", err)
	}

	return &Response{
		Username:       targetUsername,
		Status:         status,
		CloneUsername:  cloneUsername,
		CloneStatus:    cloneStatus,
		UserSecretSync: secretSync,
	}, nil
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
