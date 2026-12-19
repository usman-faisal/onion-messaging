package main

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net"
	"os"
	"strconv"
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
		log.Fatalf("failed to listen on port %s: %v", listenPort, err)
	}
	log.Println("listening on port", listenPort)

	identity, err := keyexchange.NewIdentity()
	if err != nil {
		log.Fatalf("failed to generate identity: %v", err)
	}
	l, e := strconv.Atoi(listenPort)
	if e != nil {

	}
	p, e := strconv.Atoi(peerPort)
	if e != nil {

	}
	go listen(ln, identity, uint16(l), uint16(p))

	dialPeer(peerPort, identity, uint16(l), uint16(p))
}

func listen(ln net.Listener, identity noise.DHKey, src uint16, dest uint16) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		go handleInbound(conn, identity, src, dest)
	}
}

func handleInbound(conn net.Conn, identity noise.DHKey, src uint16, dest uint16) {
	defer conn.Close()

	session, err := keyexchange.Respond(conn, identity, src, dest)
	if err != nil {
		log.Printf("handshake with %s failed: %v", conn.RemoteAddr(), err)
		return
	}
	for {
		msg, err := session.Recieve()
		if err != nil {
			if errors.Is(err, io.EOF) {
				log.Println("peer disconnected")
			} else {
				log.Printf("failed to receive message: %v", err)
			}
			return
		}
		log.Printf("Received: %s", msg)
	}
}

func dialPeer(peerPort string, identity noise.DHKey, src uint16, dest uint16) {
	var conn net.Conn
	var err error

	// only for dev, keeps retrying
	for {
		conn, err = net.Dial("tcp", "localhost:"+peerPort)
		if err == nil {
			break
		}
		log.Printf("could not reach peer, retrying in 1s: %v", err)
		time.Sleep(1 * time.Second)
	}
	defer conn.Close()
	log.Println("connected to peer on port", peerPort)

	sess, err := keyexchange.InitiateHandshake(conn, identity, src, dest)
	if err != nil {
		log.Fatalf("handshake with peer on port %s failed: %v", peerPort, err)
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				log.Printf("failed to read input: %v", err)
			}
			return
		}

		input := scanner.Text() + "\n"
		b := []byte(input)
		err := sess.Send(b, src, dest)
		if err != nil {
			log.Printf("failed to send message: %v", err)
		}
	}
}
