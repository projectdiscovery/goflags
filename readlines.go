package goflags

import (
	"bufio"
	"errors"
	"io"
	"os"
	"strings"
)

const utf8BOM = "\ufeff"

// readLines reads the lines of a file without a limit on their length and
// without the UTF-8 byte order mark some editors put in front of the first one.
// Trailing "\n" and "\r\n" are removed; a read error is returned, never
// swallowed.
func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return readLinesFrom(f)
}

func readLinesFrom(r io.Reader) ([]string, error) {
	var lines []string
	reader := bufio.NewReader(r)
	for first := true; ; first = false {
		line, err := reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return lines, err
		}
		if line != "" {
			if first {
				line = strings.TrimPrefix(line, utf8BOM)
			}
			line = strings.TrimSuffix(line, "\n")
			line = strings.TrimSuffix(line, "\r")
			lines = append(lines, line)
		}
		if err != nil {
			return lines, nil
		}
	}
}
