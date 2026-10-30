package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"wt-env/internal/config"
	envfile "wt-env/internal/env"
	gitworktree "wt-env/internal/git"
)

func runAdd(args []string) error {
	fs := flag.NewFlagSet("add", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configPath := fs.String("config", "", "configuration file path; defaults to the repository root")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 || strings.TrimSpace(fs.Arg(0)) == "" {
		return errors.New("usage: wt-env add <branch>")
	}
	branch := strings.TrimSpace(fs.Arg(0))
	cleanBranch := filepath.Clean(branch)
	if strings.HasPrefix(branch, "-") || strings.ContainsAny(branch, "\t\r\n") || filepath.IsAbs(branch) || cleanBranch != branch || branch == "." || branch == ".." {
		return fmt.Errorf("invalid branch name %q", branch)
	}

	root, err := gitworktree.Root(".")
	if err != nil {
		return fmt.Errorf("cannot add a worktree outside a Git repository: %w", err)
	}
	path := filepath.Join(filepath.Dir(root), branch)
	if _, err := os.Stat(path); err == nil {
		return fmt.Errorf("worktree path already exists: %s", path)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("check worktree path %s: %w", path, err)
	}

	cfgPath := *configPath
	if cfgPath == "" {
		cfgPath = filepath.Join(root, ".wt-env.toml")
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return fmt.Errorf("load %s: %w; run 'wt-env init' first", cfgPath, err)
	}
	baseEnv := cfg.BaseEnv
	if !filepath.IsAbs(baseEnv) {
		baseEnv = filepath.Join(filepath.Dir(cfgPath), baseEnv)
	}
	if _, err := os.Stat(baseEnv); err != nil {
		return fmt.Errorf("base environment file is unavailable at %s: %w", baseEnv, err)
	}
	worktrees, err := gitworktree.WorktreeList(root)
	if err != nil {
		return fmt.Errorf("count active worktrees for port offset: %w", err)
	}
	offset := len(worktrees)

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("prepare worktree parent directory: %w", err)
	}
	if err := gitworktree.AddWorktree(root, path, branch); err != nil {
		return fmt.Errorf("could not create worktree for branch %q: %w", branch, err)
	}
	targetEnv := filepath.Join(path, ".env")
	if err := envfile.CopyOverwrite(baseEnv, targetEnv); err != nil {
		_ = os.RemoveAll(path)
		return fmt.Errorf("worktree created but copying .env failed: %w; worktree was removed", err)
	}
	updated, err := envfile.OffsetPorts(targetEnv, offset)
	if err != nil {
		_ = os.RemoveAll(path)
		return fmt.Errorf("worktree created but port offsetting failed: %w; worktree was removed", err)
	}
	if err := envfile.WriteBaseline(targetEnv, offset); err != nil {
		_ = os.RemoveAll(path)
		return fmt.Errorf("worktree created but managed environment baseline failed: %w; worktree was removed", err)
	}
	fmt.Printf("created worktree %s\nbranch: %s\n.env copied from: %s\nport offset: +%d (%d variables updated)\n", path, branch, baseEnv, offset, updated)
	return nil
}
