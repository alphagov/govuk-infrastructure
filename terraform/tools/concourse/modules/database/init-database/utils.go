package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"math/big"
	"net/url"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
)

func generateAlphanumericPassword(length int) (string, error) {
	result := make([]byte, length)
	charsetLen := big.NewInt(int64(len(alphanumeric)))

	for i := range length {
		idx, err := rand.Int(rand.Reader, charsetLen)
		if err != nil {
			return "", err
		}
		result[i] = alphanumeric[idx.Int64()]
	}
	return string(result), nil
}

func fetchMasterCredsFromSM(ctx context.Context, event Event, h *Handler) (*url.URL, *RDSSecret, error) {
	if event.MasterSecretARN == "" {
		return nil, nil, fmt.Errorf("masterSecretARN is required")
	}
	if event.UserSecretARN == "" {
		return nil, nil, fmt.Errorf("UserSecretARN is required")
	}

	fmt.Printf("fetching master credentials from secrets manager: %s\n", event.MasterSecretARN)
	secretOut, err := h.smClient.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
		SecretId: aws.String(event.MasterSecretARN),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to retrieve master secret: %w", err)
	}
	if secretOut.SecretString == nil {
		return nil, nil, fmt.Errorf("secret %s does not contain a string payload", event.MasterSecretARN)
	}

	var masterCreds RDSSecret
	if err := json.Unmarshal([]byte(*secretOut.SecretString), &masterCreds); err != nil {
		return nil, nil, fmt.Errorf("failed to unmarshal secret JSON: %w", err)
	}

	if masterCreds.Host == "" {
		masterCreds.Host = event.DatabaseHost
	}

	if masterCreds.Engine == "" {
		masterCreds.Engine = "postgres"
	}
	if masterCreds.Port == 0 {
		masterCreds.Port = event.DatabasePort
	}
	if masterCreds.DBName == "" {
		masterCreds.DBName = "postgres"
	}

	sslMode := h.sslMode
	if sslMode == "" {
		sslMode = "require"
	}

	connURL := &url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(masterCreds.Username, masterCreds.Password),
		Host:     fmt.Sprintf("%s:%d", masterCreds.Host, masterCreds.Port),
		Path:     masterCreds.DBName,
		RawQuery: "sslmode=" + sslMode,
	}

	return connURL, &masterCreds, nil
}
