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

	var ln net.Listener
	if listenPort != 0 {
		ln, err = net.Listen("tcp", registry.Addr(listenPort))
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

	peerPubKey, ok, err := registry.Lookup(peerPort)
	if err != nil {
		log.Fatalf("failed to look up peer: %v", err)
	}
	if !ok {
		log.Fatalf("could not find peer")
		return
	}
	targetNode := registry.Node{Port: peerPort, StaticPub: peerPubKey}

	// circuit only 3 nodes guard, middle and exit
	registryNodes, err := registry.BuildCircuit(listenPort, peerPort)

	if err != nil {
		log.Fatalf("something went wrong building the circuit %v", err)
		return
	}

	node.RunClient(n, append(registryNodes, targetNode))
}
