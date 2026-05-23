package repl

import (
	"bufio"
	"os"
	"strings"
)

// loadHistory reads up to `limit` history entries from disk. Missing files are
// silently treated as empty.
func loadHistory(path string, limit int) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var lines []string
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 1<<16), 1<<20)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	return lines
}

// appendHistory persists a freshly executed line to the history file. The
// file is opened/closed per write so we don't keep an fd around.
func appendHistory(path, line string) {
	line = strings.TrimSpace(line)
	if line == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	_, _ = f.WriteString(line + "\n")
}
