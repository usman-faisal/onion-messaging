package main

import (
	"bufio"
	"errors"
	"flag"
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
	listenPort := flag.String("listen", "", "port to listen on")
	peerPort := flag.String("peer", "", "peer port to dial")
	flag.Parse()

	if *listenPort == "" && *peerPort == "" {
		log.Fatalf("usage: %s [-listen <port>] [-peer <port>]", os.Args[0])
	}

	l := parsePort(*listenPort)
	p := parsePort(*peerPort)

	identity, err := keyexchange.NewIdentity()
	if err != nil {
		log.Fatalf("failed to generate identity: %v", err)
	}

	if *listenPort != "" {
		ln, err := net.Listen("tcp", "localhost:"+*listenPort)
		if err != nil {
			log.Fatalf("failed to listen on port %s: %v", *listenPort, err)
		}
		log.Println("listening on port", *listenPort)
		go listen(ln, identity)
	}

	if *peerPort == "" {
		select {}
	}

	dialPeer(*peerPort, identity, l, p)
}

func parsePort(port string) uint16 {
	if port == "" {
		return 0
	}
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil {
		log.Fatalf("invalid port %q: %v", port, err)
	}
	return uint16(n)
}

func listen(ln net.Listener, identity noise.DHKey) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		go handleInbound(conn, identity)
	}
}

func handleInbound(conn net.Conn, identity noise.DHKey) {
	defer conn.Close()

	session, err := keyexchange.Respond(conn, identity)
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
		err := sess.Send(b)
		if err != nil {
			log.Printf("failed to send message: %v", err)
		}
	}
}
