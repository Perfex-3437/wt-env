package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"wt-env/internal/config"
	envfile "wt-env/internal/env"
	gitworktree "wt-env/internal/git"
)

func runSync(args []string) error {
	fs := flag.NewFlagSet("sync", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	configPath := fs.String("config", "", "configuration file path; defaults to the repository root")
	if err := fs.Parse(args); err != nil {
		return err
	}

	root, err := gitworktree.Root(".")
	if err != nil {
		return fmt.Errorf("cannot sync outside a Git repository: %w", err)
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
		return fmt.Errorf("list active worktrees: %w", err)
	}
	for index, worktree := range worktrees {
		if samePath(worktree.Path, root) {
			continue
		}
		target := filepath.Join(worktree.Path, ".env")
		if _, err := os.Stat(target); errors.Is(err, os.ErrNotExist) {
			if err := envfile.CopyOverwrite(baseEnv, target); err != nil {
				return fmt.Errorf("initialize %s: %w", target, err)
			}
			if _, err := envfile.OffsetPorts(target, index); err != nil {
				return fmt.Errorf("offset ports in %s: %w", target, err)
			}
			if err := envfile.WriteBaseline(target, index); err != nil {
				return fmt.Errorf("write baseline for %s: %w", target, err)
			}
			fmt.Printf("initialized %s from master .env with port offset +%d\n", worktree.Branch, index)
			continue
		} else if err != nil {
			return fmt.Errorf("check %s: %w", target, err)
		}

		result, err := envfile.MergeFromBaseWithOffset(baseEnv, target, index)
		if err != nil {
			return fmt.Errorf("sync %s: %w", worktree.Branch, err)
		}
		fmt.Printf("synced %s: %d updated, %d added, %d preserved\n", worktree.Branch, result.Updated, result.Added, result.Preserved)
	}
	return nil
}

func samePath(left, right string) bool {
	leftAbs, leftErr := filepath.Abs(left)
	rightAbs, rightErr := filepath.Abs(right)
	return leftErr == nil && rightErr == nil && filepath.Clean(leftAbs) == filepath.Clean(rightAbs)
}
