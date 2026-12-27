package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"

	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/node"
	"usman-faisal/onion-messaging/internal/registry"
	"usman-faisal/onion-messaging/internal/trace"
	"usman-faisal/onion-messaging/internal/ui"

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

type ports struct {
	listen, peer, ui, trace int
}

func parsePorts() (ports, error) {
	var p ports
	flags := []struct {
		name, usage string
		dst         *int
		value       *string
	}{
		{name: "listen", usage: "port to listen on", dst: &p.listen},
		{name: "peer", usage: "peer port to dial", dst: &p.peer},
		{name: "ui", usage: "port to serve the visualizer on, instead of running a node", dst: &p.ui},
		{name: "trace", usage: "port of a running visualizer to report every step to (debug only)", dst: &p.trace},
	}
	for i := range flags {
		flags[i].value = flag.String(flags[i].name, "", flags[i].usage)
	}
	flag.Parse()

	for _, f := range flags {
		var err error
		if *f.dst, err = parsePort(f.name, *f.value); err != nil {
			return ports{}, err
		}
	}

	if p.ui != 0 {
		if p.listen != 0 || p.peer != 0 || p.trace != 0 {
			return ports{}, errors.New("-ui runs on its own, without -listen, -peer or -trace")
		}
		return p, nil
	}
	if p.listen == 0 && p.peer == 0 {
		return ports{}, errors.New("at least one of -listen, -peer or -ui is required")
	}
	return p, nil
}

func startTrace(p ports) error {
	name := strconv.Itoa(p.listen)
	if p.listen == 0 {
		name = fmt.Sprintf("client-%d", os.Getpid())
	}
	if err := trace.Start(name, p.trace); err != nil {
		return err
	}
	log.SetOutput(io.MultiWriter(os.Stderr, trace.LogWriter{}))
	log.Printf("tracing to port %d: plaintext and routes are visible there", p.trace)
	return nil
}

func main() {
	p, err := parsePorts()
	if err != nil {
		log.Printf("%v", err)
		log.Fatalf("usage: %s [-listen <port>] [-peer <port>] [-trace <port>] | -ui <port>", os.Args[0])
	}
	if p.ui != 0 {
		log.Fatal(ui.Run(p.ui))
	}
	listenPort, peerPort := p.listen, p.peer

	var identity noise.DHKey
	if listenPort != 0 {
		identity, err = keyexchange.LoadOrCreateIdentity(listenPort)
	} else {
		identity, err = keyexchange.NewIdentity()
	}
	if err != nil {
		log.Fatalf("failed to load identity: %v", err)
	}

	if p.trace != 0 {
		if err := startTrace(p); err != nil {
			log.Fatalf("failed to start tracing: %v", err)
		}
	}
	trace.Emit(trace.Event{Kind: "start", Dest: listenPort, Key: trace.Fingerprint(identity.Public)})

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
