package cmd

import (
	"fmt"
	"io"
	"os"
)

// Execute routes the first argument to a subcommand.
func Execute(args []string) error {
	if len(args) == 0 {
		printUsage(os.Stdout)
		return nil
	}

	switch args[0] {
	case "init":
		return runInit(args[1:])
	case "add":
		return runAdd(args[1:])
	case "sync":
		return runSync(args[1:])
	case "list":
		return runList(args[1:])
	case "help", "-h", "--help":
		printUsage(os.Stdout)
		return nil
	default:
		return fmt.Errorf("unknown command %q; run 'wt-env help' for usage", args[0])
	}
}

func printUsage(w io.Writer) {
	fmt.Fprint(w, `wt-env manages environment files across Git worktrees.

Usage:
  wt-env <command> [flags]

Commands:
  init   Create a .wt-env.toml configuration file
  add    Create a sibling worktree for a branch and copy .env
  sync   Propagate master .env updates across active worktrees
  list   Show active worktrees, branches, paths, and statuses
`)
}
