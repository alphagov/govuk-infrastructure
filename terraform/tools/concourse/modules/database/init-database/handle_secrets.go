package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/google/uuid"
)

// stagePendingSecret inspects existing stages, clears any orphaned AWSPENDING label,
// and writes the new credentials exclusively under the AWSPENDING stage.
func (h *Handler) stagePendingSecret(ctx context.Context, secretARN string, creds RDSSecret) (string, string, error) {
	desc, err := h.smClient.DescribeSecret(ctx, &secretsmanager.DescribeSecretInput{
		SecretId: aws.String(secretARN),
	})
	if err != nil {
		return "", "", fmt.Errorf("failed to describe UserSecretARN: %w", err)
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

func promoteSecretVersion(ctx context.Context, h *Handler, pendingVersionID, prevCurrentVersionID, userSecretARN string) (string, string, error) {
	// Once committed, promote AWSPENDING -> AWSCURRENT
	if pendingVersionID != "" {
		// Clear pendingVersionID before promotion so the rollback defer doesn't strip AWSPENDING
		// if promotion partially succeeded or failed after DB commit.
		versionToPromote := pendingVersionID

		if err := h.promotePendingSecret(ctx, userSecretARN, versionToPromote, prevCurrentVersionID); err != nil {
			return "", "", fmt.Errorf("db transaction committed, but failed to activate pending secret version %s: %w", versionToPromote, err)
		}
		return "activated", "", nil
	}

	return "unchanged", pendingVersionID, nil
}
