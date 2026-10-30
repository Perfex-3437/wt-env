package git

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type Worktree struct {
	Path   string
	Branch string
	Head   string
	Status string
}

func Command(args ...string) (string, error) {
	return commandInDir("", args...)
}

func commandInDir(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	if dir != "" {
		cmd.Dir = dir
	}
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(output.String())
		if message == "" {
			message = err.Error()
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), message)
	}
	return output.String(), nil
}

func Root(dir string) (string, error) {
	output, err := commandInDir(dir, "rev-parse", "--show-toplevel")
	return strings.TrimSpace(output), err
}

func WorktreeList(dir string) ([]Worktree, error) {
	output, err := commandInDir(dir, "worktree", "list", "--porcelain")
	if err != nil {
		return nil, err
	}
	return parseWorktrees(output, dir)
}

func AddWorktree(dir, path, revision string) error {
	_, err := commandInDir(dir, "worktree", "add", path, revision)
	return err
}

func Status(dir string) (string, error) {
	output, err := commandInDir(dir, "status", "--porcelain")
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(output) == "" {
		return "clean", nil
	}
	return "dirty", nil
}

func parseWorktrees(output, repoDir string) ([]Worktree, error) {
	lines := strings.Split(strings.ReplaceAll(output, "\r\n", "\n"), "\n")
	var worktrees []Worktree
	for index := 0; index < len(lines); {
		if lines[index] == "" {
			index++
			continue
		}
		if !strings.HasPrefix(lines[index], "worktree ") {
			return nil, fmt.Errorf("unexpected git worktree output: %q", lines[index])
		}
		item := Worktree{Path: strings.TrimPrefix(lines[index], "worktree ")}
		index++
		for index < len(lines) && lines[index] != "" {
			switch {
			case strings.HasPrefix(lines[index], "HEAD "):
				item.Head = strings.TrimPrefix(lines[index], "HEAD ")
			case strings.HasPrefix(lines[index], "branch "):
				item.Branch = strings.TrimPrefix(lines[index], "branch ")
				item.Branch = strings.TrimPrefix(item.Branch, "refs/heads/")
			case lines[index] == "detached":
				item.Branch = "(detached)"
			}
			index++
		}
		if item.Branch == "" {
			item.Branch = "(unknown)"
		}
		status, err := Status(item.Path)
		item.Status = status
		if err != nil {
			item.Status = "unavailable"
		}
		worktrees = append(worktrees, item)
	}
	return worktrees, nil
}
