package main

import (
	"errors"
	"fmt"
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
	return "", "", errors.New("unknown command")
}

func main() {
	key, value, err := parse("PUT hello")
	if err != nil {
		fmt.Println("failed:", err)
		return
	}
	fmt.Println(key, value)
}
