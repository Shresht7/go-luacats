package luacats

import "strings"

// heredoc normalizes an indented multiline test string.
// It removes a leading newline, trims trailing whitespace, then strips the
// smallest common indentation from non-empty lines.
func heredoc(s string) string {
	if len(s) > 0 && s[0] == '\n' {
		s = s[1:]
	}
	s = strings.TrimRight(s, " \t\r\n")

	lines := strings.Split(s, "\n")
	min := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		n := 0
		for n < len(line) && (line[n] == ' ' || line[n] == '\t') {
			n++
		}
		if min == -1 || n < min {
			min = n
		}
	}
	if min <= 0 {
		return strings.Join(lines, "\n")
	}

	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			lines[i] = ""
			continue
		}
		if len(line) >= min {
			lines[i] = line[min:]
		}
	}
	return strings.Join(lines, "\n")
}
