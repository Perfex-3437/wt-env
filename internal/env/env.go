package env

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

type Entry struct {
	Key   string
	Value string
}

func Parse(path string) ([]Entry, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var entries []Entry
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok || strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("invalid env line: %q", line)
		}
		entries = append(entries, Entry{Key: strings.TrimSpace(key), Value: strings.Trim(strings.TrimSpace(value), `"'`)})
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}

func Copy(source, target string) error {
	return copyFile(source, target, false)
}

// CopyOverwrite installs the base environment into a newly created worktree.
// It is intentionally separate from Copy so ordinary sync remains conservative.
func CopyOverwrite(source, target string) error {
	return copyFile(source, target, true)
}

func copyFile(source, target string, overwrite bool) error {
	input, err := os.Open(source)
	if err != nil {
		return err
	}
	defer input.Close()

	if _, err := os.Stat(target); err == nil && !overwrite {
		return fmt.Errorf("target already exists: %s", target)
	} else if !os.IsNotExist(err) {
		if err != nil {
			return err
		}
	}
	flags := os.O_WRONLY | os.O_CREATE
	if overwrite {
		flags |= os.O_TRUNC
	} else {
		flags |= os.O_EXCL
	}
	output, err := os.OpenFile(target, flags, 0o600)
	if err != nil {
		return err
	}
	defer output.Close()
	if _, err := io.Copy(output, input); err != nil {
		return err
	}
	return output.Chmod(0o600)
}

// InjectTemplate copies source into target. It is retained as the sync-facing name.
func InjectTemplate(source, target string) error {
	return Copy(source, target)
}
