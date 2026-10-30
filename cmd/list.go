package cmd

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"text/tabwriter"

	gitworktree "wt-env/internal/git"
)

func runList(args []string) error {
	fs := flag.NewFlagSet("list", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	repo := fs.String("repo", ".", "repository directory")
	if err := fs.Parse(args); err != nil {
		return err
	}

	worktrees, err := gitworktree.WorktreeList(*repo)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("repository directory does not exist: %s", *repo)
		}
		return fmt.Errorf("cannot list worktrees: %w", err)
	}
	if len(worktrees) == 0 {
		fmt.Println("No active worktrees found.")
		return nil
	}

	writer := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(writer, "BRANCH\tPATH\tSTATUS")
	fmt.Fprintln(writer, "-------\t----\t------")
	for _, item := range worktrees {
		fmt.Fprintf(writer, "%s\t%s\t%s\n", item.Branch, item.Path, item.Status)
	}
	return writer.Flush()
}
