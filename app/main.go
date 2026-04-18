package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
)

type Value struct {
	data string
}

type Store struct {
	mu  sync.RWMutex
	data map[string]Value
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]Value),
	}
}

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	store := NewStore()

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err.Error())
			continue
		}
		go handleConnection(conn, store)
	}
}

func handleConnection(conn net.Conn, store *Store) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		args, err := parseRESP(reader)
		if err != nil {
			if err != io.EOF {
				fmt.Println("parse error:", err)
			}
			return
		}
		if len(args) == 0 {
			continue
		}
		if _, err := conn.Write(handleCommand(args)); err != nil {
			fmt.Println("write error:", err)
			return
		}
	}
}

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

func handleCommand(args []string, store *Store) []byte {
	switch strings.ToUpper(args[0]) {
	case "PING":
		return []byte("+PONG\r\n")
	case "ECHO":
		if len(args) < 2 {
			return []byte("-ERR wrong number of arguments for 'echo'\r\n")
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(args[1]), args[1]))
	case "SET":
		if len(args) < 3 {
			return []byte("-ERR wrong number of arguments for 'set'\r\n")
		}
		store.mu.Lock()
		store.data[args[1]] = Value{data: args[2]}
		store.mu.Unlock()
		return []byte("+OK\r\n")
	case "GET":
		if len(args) < 2 {
			return []byte("-ERR wrong number of arguments for 'get'\r\n")
		}
		store.mu.RLock()
		value, exists := store.data[args[1]]
		store.mu.RUnlock()
		if !exists {
			return []byte("$-1\r\n") // RESP null bulk string
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(value.data), value.data))
	default:
		return []byte(fmt.Sprintf("-ERR unknown command '%s'\r\n", args[0]))
	}
}
