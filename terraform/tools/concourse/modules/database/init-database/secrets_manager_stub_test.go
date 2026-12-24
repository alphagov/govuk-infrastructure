package main

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/google/uuid"
)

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

func (f *fakeSecretsManager) seedSecret(arn, value string) string {
	f.mu.Lock()
	defer f.mu.Unlock()

	s := &fakeSecret{
		versions: make(map[string]string),
		stages:   make(map[string][]string),
	}
	vID := uuid.NewString()
	if value != "" {
		s.versions[vID] = value
		s.stages[vID] = []string{stageCurrent}
	}
	f.secrets[arn] = s
	f.transitions[arn] = nil
	f.putCalls[arn] = 0

	return vID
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
		if slices.Contains(stages, targetStage) {
			val := sec.versions[vID]
			return &secretsmanager.GetSecretValueOutput{
				ARN:           aws.String(arn),
				VersionId:     aws.String(vID),
				SecretString:  aws.String(val),
				VersionStages: append([]string(nil), stages...),
			}, nil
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
		if !slices.Contains(sec.stages[moveTo], stage) {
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
