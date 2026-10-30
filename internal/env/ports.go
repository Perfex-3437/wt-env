package env

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// OffsetPorts adds offset to numeric variables whose names end in PORT.
// It returns the number of updated assignments. Comments, blank lines, and
// non-port variables are preserved.
func OffsetPorts(path string, offset int) (int, error) {
	if offset < 0 {
		return 0, fmt.Errorf("port offset must not be negative: %d", offset)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, err
	}
	output, updated := offsetPortsText(string(data), offset)
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	if err := os.WriteFile(path, []byte(output), info.Mode().Perm()); err != nil {
		return 0, err
	}
	return updated, nil
}

func offsetPortsText(content string, offset int) (string, int) {
	newline := "\n"
	if strings.Contains(content, "\r\n") {
		newline = "\r\n"
	}
	content = strings.ReplaceAll(content, "\r\n", "\n")
	lines := strings.Split(content, "\n")
	updated := 0
	for index, line := range lines {
		rewritten, changed := offsetPortLine(line, offset)
		if changed {
			lines[index] = rewritten
			updated++
		}
	}
	output := strings.Join(lines, "\n")
	if newline == "\r\n" {
		output = strings.ReplaceAll(output, "\n", "\r\n")
	}
	return output, updated
}

func offsetPortLine(line string, offset int) (string, bool) {
	equal := strings.IndexByte(line, '=')
	if equal < 0 {
		return line, false
	}
	left := line[:equal]
	key := strings.TrimSpace(left)
	if strings.HasPrefix(key, "export ") {
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
	}
	if key == "" || !strings.HasSuffix(strings.ToUpper(key), "PORT") {
		return line, false
	}

	right := line[equal+1:]
	leading := right[:len(right)-len(strings.TrimLeft(right, " \t"))]
	valueAndComment := strings.TrimSpace(right)
	comment := ""
	for _, marker := range []string{" #", "\t#"} {
		if index := strings.Index(valueAndComment, marker); index >= 0 {
			comment = valueAndComment[index:]
			valueAndComment = strings.TrimSpace(valueAndComment[:index])
			break
		}
	}
	if valueAndComment == "" {
		return line, false
	}

	quote := byte(0)
	if len(valueAndComment) >= 2 && ((valueAndComment[0] == '\'' && valueAndComment[len(valueAndComment)-1] == '\'') || (valueAndComment[0] == '"' && valueAndComment[len(valueAndComment)-1] == '"')) {
		quote = valueAndComment[0]
		valueAndComment = valueAndComment[1 : len(valueAndComment)-1]
	}
	port, err := strconv.Atoi(valueAndComment)
	if err != nil || port < 0 {
		return line, false
	}
	updated := strconv.Itoa(port + offset)
	if quote != 0 {
		updated = string(quote) + updated + string(quote)
	}
	if comment != "" {
		comment = " " + strings.TrimSpace(comment)
	}
	return left + "=" + leading + updated + comment, true
}
