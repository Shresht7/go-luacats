package main

import "strings"

func heredoc(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if len(s) > 0 && s[0] == '\n' {
		s = s[1:]
	}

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
	if min > 0 {
		for i, line := range lines {
			if strings.TrimSpace(line) == "" {
				if line != "" {
					lines[i] = ""
				}
				continue
			}
			if len(line) >= min {
				lines[i] = line[min:]
			}
		}
	}

	return strings.Join(lines, "\n")
}
