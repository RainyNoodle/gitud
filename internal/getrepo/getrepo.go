package getrepo

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/google/go-github/v55/github"
)

func RepoByCloning(ctx context.Context, repoUrl, tmpDir string) error {
	cmd := exec.Command("git", "clone", repoUrl, tmpDir)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err := cmd.Run()
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return fmt.Errorf("clone cancelled by user")
		}
		return fmt.Errorf("git clone failed: %w", err)
	}

	return nil
}
func RepoByApi(ctx context.Context, repoUrl, tmpDir string, client *github.Client) error {
	owner, repo := parseGitHubURL(repoUrl)
	fileContent, _, _, err := client.Repositories.GetContents(
		ctx,
		owner,
		repo,
		"go.mod",
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to fetch go.mod: %w", err)
	}

	content, err := base64.StdEncoding.DecodeString(*fileContent.Content)
	if err != nil {
		return fmt.Errorf("failed to decode go.mod: %w", err)
	}

	modPath := filepath.Join(tmpDir, "go.mod")
	if err := os.WriteFile(modPath, content, 0644); err != nil {
		return fmt.Errorf("failed to write go.mod: %w", err)
	}

	return nil
}

func parseGitHubURL(repo string) (string, string) {
	u, err := url.Parse(repo)
	if err != nil {
		panic(err)
	}

	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 {
		panic("invalid GitHub URL")
	}

	return parts[0], parts[1]
}
