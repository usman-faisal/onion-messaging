package main

import (
	"bufio"
	"log"
	"net"
	"os"
	"usman-faisal/onion-messaging/shared"
)

func handle(conn net.Conn) {
	defer conn.Close()

	scanner := bufio.NewScanner(conn)
	for scanner.Scan() {
		m := shared.UnwrapMessage(scanner.Bytes())
		switch m.MessageType {
		case shared.MsgTransport:
			log.Println("Received body:", string(m.Message))
		case shared.MsgHandshakeInit:
			log.Println("Received body for handshake:", string(m.Message))
		case shared.MsgHandshakeResp:
			log.Println("Received body for handshake response:", string(m.Message))
		}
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
