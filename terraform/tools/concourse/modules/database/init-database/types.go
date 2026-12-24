package main

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

// Event matches the incoming Lambda JSON payload.
type Event struct {
	MasterSecretARN string `json:"MasterSecretARN"`
	UserSecretARN   string `json:"UserSecretARN"`
	DatabaseHost    string `json:"DatabaseHost"`
	DatabasePort    int    `json:"DatabasePort"`
}

// Response provides status feedback for both roles and the user secret.
type Response struct {
	Username       string `json:"username"`
	Status         string `json:"status"`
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

type Password struct {
	PrimaryAction        string
	PendingVersionID     string
	PrevCurrentVersionID string
}

type Handler struct {
	smClient SecretsManagerAPI
	sslMode  string // defaults to "require" when empty
}
