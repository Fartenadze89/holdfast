package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"strings"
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
		scanner := bufio.NewScanner(conn)
		for scanner.Scan() {
			line := scanner.Text()
			command, message, err := parse(line)
			if err != nil {
				fmt.Fprintln(conn, "failed:", err)
				continue
			}
			if command == "GET" {
				if len(messages) == 0 {
					fmt.Fprintln(conn, "EMPTY")
					continue
				}
				fmt.Fprintln(conn, messages[0])
				messages = messages[1:]
				continue
			}
			messages = append(messages, message)
			fmt.Fprintln(conn, "OK")
		}
		if err := scanner.Err(); err != nil {
			fmt.Println("read failed:", err)
		}
		conn.Close()
	}

}
