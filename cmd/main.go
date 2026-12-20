package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"strconv"

	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/node"
	"usman-faisal/onion-messaging/internal/registry"
	utils "usman-faisal/onion-messaging/shared"

	"github.com/flynn/noise"
)

func parsePort(name, value string) (int, error) {
	if value == "" {
		return 0, nil
	}
	p, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s port %q: %w", name, value, err)
	}
	if p < 1 || p > 65535 {
		return 0, fmt.Errorf("invalid %s port %d: must be between 1 and 65535", name, p)
	}
	return p, nil
}

func parsePorts() (listenPort int, peerPort int, err error) {
	listenFlag := flag.String("listen", "", "port to listen on")
	peerFlag := flag.String("peer", "", "peer port to dial")
	flag.Parse()

	if *listenFlag == "" && *peerFlag == "" {
		return 0, 0, errors.New("at least one of -listen or -peer is required")
	}

	listenPort, err = parsePort("listen", *listenFlag)
	if err != nil {
		return 0, 0, err
	}

	peerPort, err = parsePort("peer", *peerFlag)
	if err != nil {
		return 0, 0, err
	}

	return listenPort, peerPort, nil
}

func main() {
	listenPort, peerPort, err := parsePorts()
	if err != nil {
		log.Printf("%v", err)
		log.Fatalf("usage: %s [-listen <port>] [-peer <port>]", os.Args[0])
	}

	var identity noise.DHKey
	if listenPort != 0 {
		identity, err = keyexchange.LoadOrCreateIdentity(listenPort)
	} else {
		identity, err = keyexchange.NewIdentity()
	}
	if err != nil {
		log.Fatalf("failed to load identity: %v", err)
	}

	n := node.New(identity)

	if listenPort != 0 {
		if err := registry.Register(listenPort, identity.Public); err != nil {
			log.Fatalf("failed to register port %d: %v", listenPort, err)
		}
	}

	var registryNode registry.Node
	if peerPort != 0 {
		pub, ok, err := registry.Lookup(peerPort)
		if err != nil {
			log.Fatalf("failed to look up peer %d: %v", peerPort, err)
		}
		if !ok {
			log.Fatalf("peer %d is not in the registry", peerPort)
		}
		registryNode = registry.Node{
			Port:      peerPort,
			StaticPub: pub,
		}
	}

	var ln net.Listener
	if listenPort != 0 {
		ln, err = net.Listen("tcp", utils.AddrFromPort(listenPort))
		if err != nil {
			log.Fatalf("failed to listen on port %d: %v", listenPort, err)
		}
		log.Println("listening on port", listenPort)
	}

	if peerPort == 0 {
		n.Serve(ln)
		return
	}

	if ln != nil {
		go n.Serve(ln)
	}

	sess, err := n.Dial(registryNode)
	if err != nil {
		log.Fatal(err)
	}
	defer sess.Close()

	if err := node.SendLines(sess, os.Stdin); err != nil {
		log.Printf("failed to read input: %v", err)
	}
}
