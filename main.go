package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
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
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println("you typed:", line)
		key, value, err := parse(line)
		if err != nil {
			fmt.Println("failed:", err)
			continue
		}
		fmt.Println(key, value)
	}
}
