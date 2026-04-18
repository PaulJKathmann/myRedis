package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
)

var globalStore = NewStore()

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err.Error())
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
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

func handleCommand(args []string) []byte {
	switch strings.ToUpper(args[0]) {
	case "PING":
		return []byte("+PONG\r\n")
	case "ECHO":
		if len(args) < 2 {
			return []byte("-ERR wrong number of arguments for 'echo'\r\n")
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(args[1]), args[1]))
	case "SET":
		argCount := len(args)
		switch argCount {
		case 3:
			// SET key value
			globalStore.Set(args[1], args[2])
		case 5:
			// SET key value EX seconds
			if strings.ToUpper(args[3]) != "EX" && strings.ToUpper(args[3]) != "PX" {
				return []byte("-ERR syntax error\r\n")
			}
			if _, err := strconv.Atoi(args[4]); err != nil {
				return []byte("-ERR invalid expire time\r\n")
			}
			multiplier := 1
			if strings.ToUpper(args[3]) == "EX" {
				// EX means seconds, convert to milliseconds
				multiplier = 1000
			}
			expiryTimeMillis, _ := strconv.Atoi(args[4])
			globalStore.SetWithExpiration(args[1], args[2], expiryTimeMillis*multiplier)
		default:
				return []byte("-ERR wrong number of arguments for 'set'\r\n")
		}
		
		return []byte("+OK\r\n")
	case "GET":
		if len(args) < 2 {
			return []byte("-ERR wrong number of arguments for 'get'\r\n")
		}
		value, exists := globalStore.Get(args[1])
		if !exists {
			return []byte("$-1\r\n") // RESP null bulk string
		}
		return []byte(fmt.Sprintf("$%d\r\n%s\r\n", len(value), value))
	default:
		return []byte(fmt.Sprintf("-ERR unknown command '%s'\r\n", args[0]))
	}
}
