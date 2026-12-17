package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/shared"
)

func main() {
	if len(os.Args) < 1 {
		log.Println("failed to connect to server")
	}

	port := os.Args[1]

	conn, err := net.Dial("tcp", "localhost:"+port)
	if err != nil {
		log.Println("failed to connect to server", err)
	}
	scanner := bufio.NewScanner(os.Stdin)
	for {

		fmt.Print("> ")
		if scanner.Scan() {
			input := scanner.Text() + "\n"
			b := []byte(input)

			hs := keyexchange.NewHandshake()
			go hs.InitiateHandShake(conn)
			wrappedMsg, err := shared.WrapMessage(b, shared.MsgTransport)
			if err != nil {
				log.Println(err)
			}
			conn.Write(wrappedMsg)
		}

	}
}
