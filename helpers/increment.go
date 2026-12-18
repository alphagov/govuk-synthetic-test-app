package helpers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// IncrementCanaryVersion clones the canary repo, increments the version in the .version file,
// and commits the change back to the repo. It returns the new commit SHA.
func IncrementCanaryVersion(ctx context.Context, repoUrl, beforeCommitTag, githubToken string) (string, error) {
	tempDir, err := os.MkdirTemp(".", "canary-version-bump-*")
	if err != nil {
		return "", fmt.Errorf("failed to create temp dir: %w", err)
	}

	defer func() {
		closeErr := os.RemoveAll(tempDir)

		if err == nil {
			err = closeErr
		}
	}()

	tokenUrl, err := addTokenToUrl(repoUrl, githubToken)
	if err != nil {
		return "", fmt.Errorf("failed to add token to url: %w", err)
	}

	if err := clone(ctx, tokenUrl, tempDir); err != nil {
		return "", fmt.Errorf("failed to clone repo: %w", err)
	}

	versionFilePath := filepath.Join(tempDir, ".version")

	tagVersionStr := strings.TrimSpace(string(beforeCommitTag))
	if tagVersionStr == "" {
		return "", fmt.Errorf(".version file is empty")
	}

	fileVersion, err := os.ReadFile(versionFilePath)
	if err != nil {
		return "", fmt.Errorf("failed to read file version: %w", err)
	}

	fileVersionStr := strings.TrimSpace(string(fileVersion))
	if tagVersionStr == "" {
		return "", fmt.Errorf(".version file is empty")
	}

	newVersion, err := incrementVersion(ctx, tagVersionStr, fileVersionStr)
	if err != nil {
		return "", fmt.Errorf("failed to increment version: %w", err)
	}

	if err := os.WriteFile(versionFilePath, []byte(newVersion), 0o644); err != nil {
		return "", fmt.Errorf("failed to write new version: %w", err)
	}

	if err := commitAndPush(ctx, tempDir, tokenUrl, newVersion); err != nil {
		return "", fmt.Errorf("failed to commit and push: %w", err)
	}

	headSha, err := getHeadSha(ctx, tempDir)
	if err != nil {
		return "", err
	}

	return headSha, err
}

func incrementVersion(ctx context.Context, tagVersion, fileVersion string) (string, error) {
	cleanTagVersionStr := strings.TrimPrefix(tagVersion, "v")
	cleanFileVersionStr := strings.TrimPrefix(fileVersion, "v")

	tagVersionNum, err := strconv.Atoi(cleanTagVersionStr)
	if err != nil {
		return "", fmt.Errorf("unsupported version format: %d", tagVersionNum)
	}

	fileVersionNum, err := strconv.Atoi(cleanFileVersionStr)
	if err != nil {
		return "", fmt.Errorf("unsupported version format: %d", fileVersionNum)
	}

	if fileVersionNum > tagVersionNum {
		err := pushMissingTag(ctx, fmt.Sprintf("v%d", tagVersionNum+1))
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("v%d", fileVersionNum+1), nil
	}

	return fmt.Sprintf("v%d", tagVersionNum+1), nil
}
