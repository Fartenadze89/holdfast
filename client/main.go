package main

import (
	"fmt"
	"io"
	"net"
	"os"
)

func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:4000")
	if err != nil {
		fmt.Println("cannot connect:", err)
		return
	}
	fmt.Println("connected, type a command")
	go io.Copy(conn, os.Stdin)
	io.Copy(os.Stdout, conn)
}
