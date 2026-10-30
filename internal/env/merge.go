package env

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type MergeResult struct {
	Updated   int
	Added     int
	Preserved int
}

// BaselinePath is an ignored sidecar containing the last values managed by wt-env.
// It lets sync distinguish a propagated value from a developer's local override.
func BaselinePath(envPath string) string {
	return filepath.Join(filepath.Dir(envPath), ".wt-env.base")
}

// WriteBaseline records the generated worktree values and its port offset.
func WriteBaseline(envPath string, offset int) error {
	values, err := assignmentValues(envPath)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(BaselinePath(envPath), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := fmt.Fprintf(file, "offset=%d\n", offset); err != nil {
		return err
	}
	for key, value := range values {
		if _, err := fmt.Fprintf(file, "%s=%s\n", key, value); err != nil {
			return err
		}
	}
	return nil
}

// MergeFromBase propagates base values without replacing local overrides.
// New keys are appended. For managed keys, a value is updated only when the
// current worktree value still matches the last wt-env baseline.
func MergeFromBase(basePath, targetPath string) (MergeResult, error) {
	return MergeFromBaseWithOffset(basePath, targetPath, 0)
}

// MergeFromBaseWithOffset is used for unmanaged worktrees where a baseline is
// unavailable. Existing values remain protected, while newly added port keys
// receive the supplied worktree offset.
func MergeFromBaseWithOffset(basePath, targetPath string, defaultOffset int) (MergeResult, error) {
	if defaultOffset < 0 {
		return MergeResult{}, fmt.Errorf("port offset must not be negative: %d", defaultOffset)
	}
	baseData, err := os.ReadFile(basePath)
	if err != nil {
		return MergeResult{}, err
	}
	targetData, err := os.ReadFile(targetPath)
	if err != nil {
		return MergeResult{}, err
	}
	baseLines := strings.Split(strings.ReplaceAll(string(baseData), "\r\n", "\n"), "\n")
	targetLines := strings.Split(strings.ReplaceAll(string(targetData), "\r\n", "\n"), "\n")
	baseValues := assignmentValuesFromLines(baseLines)
	targetValues := assignmentValuesFromLines(targetLines)
	baseline, offset, hasBaseline, err := readBaseline(targetPath)
	if err != nil {
		return MergeResult{}, err
	}
	if !hasBaseline {
		offset = defaultOffset
	}

	result := MergeResult{}
	nextBaseline := make(map[string]string, len(baseline))
	for key, value := range baseline {
		nextBaseline[key] = value
	}
	for key := range baseValues {
		targetIndex, exists := findAssignment(targetLines, key)
		if !exists {
			line := findAssignmentLine(baseLines, key)
			if isPortKey(key) {
				line, _ = offsetPortLine(line, offset)
			}
			targetLines = appendBeforeTrailingEmpty(targetLines, line)
			targetValues[key] = assignmentValue(line)
			nextBaseline[key] = targetValues[key]
			result.Added++
			continue
		}

		if !hasBaseline {
			result.Preserved++
			continue
		}
		if baseline[key] != targetValues[key] {
			result.Preserved++
			continue
		}
		line := findAssignmentLine(baseLines, key)
		if isPortKey(key) {
			line, _ = offsetPortLine(line, offset)
		}
		targetLines[targetIndex] = line
		targetValues[key] = assignmentValue(line)
		nextBaseline[key] = targetValues[key]
		result.Updated++
	}

	output := strings.Join(targetLines, "\n")
	if strings.Contains(string(targetData), "\r\n") {
		output = strings.ReplaceAll(output, "\n", "\r\n")
	}
	info, err := os.Stat(targetPath)
	if err != nil {
		return MergeResult{}, err
	}
	if err := os.WriteFile(targetPath, []byte(output), info.Mode().Perm()); err != nil {
		return MergeResult{}, err
	}
	if hasBaseline {
		if err := writeBaselineValues(targetPath, offset, nextBaseline); err != nil {
			return MergeResult{}, err
		}
	}
	return result, nil
}

func appendBeforeTrailingEmpty(lines []string, line string) []string {
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		return append(lines[:len(lines)-1], line, "")
	}
	return append(lines, line)
}

func assignmentValues(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return assignmentValuesFromLines(strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")), nil
}

func assignmentValuesFromLines(lines []string) map[string]string {
	values := make(map[string]string)
	for _, line := range lines {
		key := assignmentKey(line)
		if key != "" {
			values[key] = assignmentValue(line)
		}
	}
	return values
}

func assignmentKey(line string) string {
	equal := strings.IndexByte(line, '=')
	if equal < 0 {
		return ""
	}
	key := strings.TrimSpace(line[:equal])
	if strings.HasPrefix(key, "export ") {
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
	}
	if key == "" || strings.HasPrefix(key, "#") {
		return ""
	}
	return key
}

func assignmentValue(line string) string {
	equal := strings.IndexByte(line, '=')
	if equal < 0 {
		return ""
	}
	value := strings.TrimSpace(line[equal+1:])
	for _, marker := range []string{" #", "\t#"} {
		if index := strings.Index(value, marker); index >= 0 {
			value = strings.TrimSpace(value[:index])
			break
		}
	}
	return value
}

func findAssignment(lines []string, key string) (int, bool) {
	for index, line := range lines {
		if assignmentKey(line) == key {
			return index, true
		}
	}
	return 0, false
}

func findAssignmentLine(lines []string, key string) string {
	index, ok := findAssignment(lines, key)
	if !ok {
		return key + "="
	}
	return lines[index]
}

func isPortKey(key string) bool {
	return strings.HasSuffix(strings.ToUpper(key), "PORT")
}

func readBaseline(envPath string) (map[string]string, int, bool, error) {
	file, err := os.Open(BaselinePath(envPath))
	if os.IsNotExist(err) {
		return nil, 0, false, nil
	}
	if err != nil {
		return nil, 0, false, err
	}
	defer file.Close()

	values := make(map[string]string)
	offset := 0
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		key, value, ok := strings.Cut(strings.TrimSpace(scanner.Text()), "=")
		if !ok {
			return nil, 0, false, fmt.Errorf("invalid baseline line: %q", scanner.Text())
		}
		if key == "offset" {
			offset, err = strconv.Atoi(value)
			if err != nil || offset < 0 {
				return nil, 0, false, fmt.Errorf("invalid baseline offset %q", value)
			}
			continue
		}
		values[key] = value
	}
	if err := scanner.Err(); err != nil {
		return nil, 0, false, err
	}
	return values, offset, true, nil
}

func writeBaselineValues(envPath string, offset int, values map[string]string) error {
	file, err := os.OpenFile(BaselinePath(envPath), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	if _, err := fmt.Fprintf(file, "offset=%d\n", offset); err != nil {
		return err
	}
	for key, value := range values {
		if _, err := fmt.Fprintf(file, "%s=%s\n", key, value); err != nil {
			return err
		}
	}
	return nil
}
