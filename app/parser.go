package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// parseRESP reads one RESP array of bulk strings from the reader.
func parseRESP(reader *bufio.Reader) ([]string, error) {
	line, err := readLine(reader)
	if err != nil {
		return nil, err
	}
	if len(line) == 0 || line[0] != '*' {
		return nil, fmt.Errorf("expected array, got %q", line)
	}
	count, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, fmt.Errorf("invalid array count: %w", err)
	}

	args := make([]string, count)
	for i := 0; i < count; i++ {
		s, err := readBulkString(reader)
		if err != nil {
			return nil, err
		}
		args[i] = s
	}
	return args, nil
}

func readBulkString(reader *bufio.Reader) (string, error) {
	line, err := readLine(reader)
	if err != nil {
		return "", err
	}
	if len(line) == 0 || line[0] != '$' {
		return "", fmt.Errorf("expected bulk string, got %q", line)
	}
	length, err := strconv.Atoi(line[1:])
	if err != nil {
		return "", fmt.Errorf("invalid bulk length: %w", err)
	}

	buf := make([]byte, length)
	if _, err := io.ReadFull(reader, buf); err != nil {
		return "", err
	}
	// consume trailing \r\n after the payload
	if _, err := readLine(reader); err != nil {
		return "", err
	}
	return string(buf), nil
}

func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r"), nil
}