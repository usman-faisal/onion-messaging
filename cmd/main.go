package main

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"time"

	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"

	"github.com/flynn/noise"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatalf("usage: %s <port> [peerPort]", os.Args[0])
	}

	listenPort := os.Args[1]
	peerPort := listenPort
	if len(os.Args) >= 3 {
		peerPort = os.Args[2]
	}

	ln, err := net.Listen("tcp", "localhost:"+listenPort)
	if err != nil {
		log.Fatal("failed to start server: ", err)
	}
	log.Println("listening on port", listenPort)

	identity, err := keyexchange.NewIdentity()
	if err != nil {
		log.Fatalln("failed generating identity ", err)
	}

	go listen(ln, identity)

	dialPeer(peerPort, identity)
}

func listen(ln net.Listener, identity noise.DHKey) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Println("failed to accept", err)
			continue
		}

		go handleInbound(conn, identity)
	}
}

func handleInbound(conn net.Conn, identity noise.DHKey) {
	defer conn.Close()

	session, err := keyexchange.Respond(conn, identity)
	if err != nil {
		log.Fatalf("Can't generate secure session")
	}
	for {
		msg, err := session.Recieve()
		if err != nil {
			if errors.Is(err, io.EOF) {
				log.Println("peer disconnected")
			} else {
				log.Println("receive error:", err)
			}
			return
		}
		log.Printf("Received: %s", msg)
	}
}

func dialPeer(peerPort string, identity noise.DHKey) {
	var conn net.Conn
	var err error
	for {
		conn, err = net.Dial("tcp", "localhost:"+peerPort)
		if err == nil {
			break
		}
		log.Println("peer not up yet, retrying in 1s...")
		time.Sleep(1 * time.Second)
	}
	defer conn.Close()
	log.Println("connected to peer on port", peerPort)

	sess, err := keyexchange.InitiateHandShake(conn, identity)
	if err != nil {
		log.Fatalln("unable to generate secure session", err)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		if !scanner.Scan() {
			return
		}

		input := scanner.Text() + "\n"
		b := []byte(input)
		err := sess.Send(b)
		if err != nil {
			log.Println("something went wrong sending msg", err)
		}
	}
}
