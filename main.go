package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
)

func parse(line string) (string, string, error) {
	command, message, found := strings.Cut(line, " ")
	if command == "PUT" {
		if !found {
			return "", "", errors.New("PUT needs a message")
		}
		return command, message, nil
	}
	if command == "GET" {
		if !found {
			return command, message, nil
		}
		return "", "", errors.New("GET takes no message")
	}
	return "", "", errors.New("unknown command")
}

func main() {
	var messages []string
	var mu sync.Mutex

	listener, err := net.Listen("tcp", "127.0.0.1:4000")
	if err != nil {
		fmt.Println("cannot listen:", err)
		return
	}
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("accept failed", err)
			continue
		}
		go func() {
			scanner := bufio.NewScanner(conn)
			for scanner.Scan() {
				line := scanner.Text()
				command, message, err := parse(line)
				if err != nil {
					fmt.Fprintln(conn, "failed:", err)
					continue
				}
				if command == "GET" {
					mu.Lock()
					if len(messages) == 0 {
						mu.Unlock()
						fmt.Fprintln(conn, "EMPTY")
						continue
					}
					msg := messages[0]
					messages = messages[1:]
					mu.Unlock()
					fmt.Fprintln(conn, msg)
					continue
				}
				mu.Lock()
				messages = append(messages, message)
				mu.Unlock()
				fmt.Fprintln(conn, "OK")
			}
			if err := scanner.Err(); err != nil {
				fmt.Println("read failed:", err)
			}
			conn.Close()
		}()
	}
}
