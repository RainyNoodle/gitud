package gitud

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/RainyNoodle/gitud/internal/flagparser"
	"github.com/RainyNoodle/gitud/internal/getrepo"

	"golang.org/x/mod/modfile"

	"github.com/google/go-github/v55/github"
)

type Output struct {
	ModuleName   string
	GoVersion    string
	Dependencies []ModuleInfo
}
type ModuleInfo struct {
	Path    string `json:"Path"`
	Version string `json:"Version"`
	Update  *struct {
		Path    string `json:"Path"`
		Version string `json:"Version"`
		Time    string `json:"Time"`
	} `json:"Update"`
	Indirect bool `json:"Indirect"`
	Main     bool `json:"Main"`
}

func GitUtil(flags flagparser.Flags) (*Output, error) {
	tmpDir, err := os.MkdirTemp("", "repo")
	if err != nil {
		return nil, err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	defer func() {
		fmt.Println("Cleaning up temporary directory...")
		if err := os.RemoveAll(tmpDir); err != nil {
			fmt.Fprintf(os.Stderr, "Error cleaning up: %v\n", err)
		} else {
			fmt.Println("Clean up done")
		}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("operation cancelled")
	default:
	}

	err = getRepo(ctx, flags.Repository, flags.Method, tmpDir)
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return nil, fmt.Errorf("operation cancelled by user")
		}
		return nil, err
	}
	fmt.Println("Successfully got repository: ", flags.Repository)

	moduleName, goVersion, err := readGoMod(tmpDir)
	if err != nil {
		return nil, err
	}
	fmt.Println("Successfully read go.mod")

	dependencies, err := getDependencies(tmpDir)
	if err != nil {
		if strings.Contains(err.Error(), "no required module") ||
			strings.Contains(err.Error(), "no dependencies") {
			fmt.Println("No dependencies found")
			dependencies = []ModuleInfo{}
		} else {
			return nil, err
		}
	}
	fmt.Println("Successfully got dependencies")

	output := Output{
		ModuleName:   moduleName,
		GoVersion:    goVersion,
		Dependencies: dependencies,
	}
	return &output, nil
}

func getRepo(ctx context.Context, repoUrl, getRepoMethod, tmpDir string) error {
	var err error
	switch getRepoMethod {
	case "clone":
		err = getrepo.RepoByCloning(ctx, repoUrl, tmpDir)
		if err != nil {
			return err
		}
	default:
		fmt.Fprintf(os.Stderr, "Unknown method: %s, using api\n", getRepoMethod)
		fallthrough
	case "api":
		client := github.NewClient(nil)

		if token := os.Getenv("GITHUB_TOKEN"); token != "" {
			client = github.NewClient(nil).WithAuthToken(token)
		}
		err = getrepo.RepoByApi(ctx, repoUrl, tmpDir, client)
		if err != nil {
			return err
		}
		goSumPath := filepath.Join(tmpDir, "go.sum")
		fmt.Println("Creating go.sum file...")
		if err = os.WriteFile(goSumPath, []byte(""), 0644); err != nil {
			fmt.Printf("Warning: could not create go.sum: %v\n", err)
		}

		fmt.Println("Downloading dependencies...")
		downloadCmd := exec.Command("go", "mod", "download")
		downloadCmd.Dir = tmpDir
		downloadCmd.Stdout = os.Stdout
		downloadCmd.Stderr = os.Stderr
		if err = downloadCmd.Run(); err != nil {
			fmt.Printf("Warning: go mod download failed: %v\n", err)
		}
	}
	return nil
}

func readGoMod(tmpDir string) (string, string, error) {
	modPath := filepath.Join(tmpDir, "go.mod")
	data, err := os.ReadFile(modPath)
	if err != nil {
		return "", "", err
	}

	modFile, err := modfile.Parse("go.mod", data, nil)
	if err != nil {
		return "", "", err
	}

	return modFile.Module.Mod.Path, modFile.Go.Version, nil
}

func getDependencies(tmpDir string) ([]ModuleInfo, error) {
	cmd := exec.Command("go", "list", "-m", "-u", "-json", "all")
	cmd.Dir = tmpDir

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("cant't get dependencies: %v", err)
	}

	var results []ModuleInfo
	decoder := json.NewDecoder(bytes.NewReader(output))

	for decoder.More() {
		var module ModuleInfo
		if err := decoder.Decode(&module); err != nil {
			return nil, fmt.Errorf("failed to decode module info: %w", err)
		}

		if module.Main {
			continue
		}

		results = append(results, module)
	}
	return results, nil
}
