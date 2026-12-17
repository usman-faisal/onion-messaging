package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func handle(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		fmt.Println("Received body:", scanner.Text())
	}
}

func main() {
	if len(os.Args) < 1 {
		log.Println("failed to connect to server")
	}

	port := os.Args[1]
	ln, err := net.Listen("tcp", "localhost:"+port)
	if err != nil {
		log.Println("failed to connect to server", err)
	}
	for {

		conn, err := ln.Accept()
		if err != nil {
			log.Println("failed to accept", err)
		}

		go handle(conn)
	}
}
