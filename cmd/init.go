package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"wt-env/internal/config"
	gitworktree "wt-env/internal/git"
)

func runInit(args []string) error {
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configPath := fs.String("config", "", "configuration file path; defaults to the repository root")
	if err := fs.Parse(args); err != nil {
		return err
	}

	root, err := gitworktree.Root(".")
	if err != nil {
		return fmt.Errorf("cannot initialize outside a Git repository: %w", err)
	}
	path := *configPath
	if path == "" {
		path = filepath.Join(root, ".wt-env.toml")
	}
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("configuration already exists: %s", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check configuration %s: %w", path, err)
	}

	baseEnv := filepath.Join(root, ".env")
	if _, err := os.Stat(baseEnv); errors.Is(err, os.ErrNotExist) {
		fmt.Printf("warning: no base .env found at %s; add will require one\n", baseEnv)
	} else if err != nil {
		return fmt.Errorf("check base .env: %w", err)
	} else {
		fmt.Printf("found base .env: %s\n", baseEnv)
	}

	if err := config.Default(".env").Save(path); err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	fmt.Printf("created %s\n", path)
	return nil
}
