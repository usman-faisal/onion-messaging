package main

import (
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/node"
	"usman-faisal/onion-messaging/internal/registry"
	"usman-faisal/onion-messaging/internal/ui"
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

func fatal(format string, args ...any) {
	ui.EndPrompt()
	ui.Error(format, args...)
	os.Exit(1)
}

func waitForPeer(port int) registry.Node {
	waiting := false
	for {
		pub, ok, err := registry.Lookup(port)
		if err != nil {
			fatal("couldn't read the registry: %v", err)
		}
		if ok {
			return registry.Node{Port: port, StaticPub: pub}
		}
		if !waiting {
			ui.Info("waiting for node %d to come online…", port)
			waiting = true
		}
		time.Sleep(1 * time.Second)
	}
}

func main() {
	listenPort, peerPort, err := parsePorts()
	if err != nil {
		ui.Error("%v", err)
		fmt.Printf("  usage: %s [-listen <port>] [-peer <port>]\n", os.Args[0])
		os.Exit(2)
	}

	var identity noise.DHKey
	if listenPort != 0 {
		identity, err = keyexchange.LoadOrCreateIdentity(listenPort)
	} else {
		identity, err = keyexchange.NewIdentity()
	}
	if err != nil {
		fatal("couldn't load identity: %v", err)
	}

	n := node.New(identity)

	fields := [][2]string{}
	if listenPort != 0 {
		fields = append(fields,
			[2]string{"node", strconv.Itoa(listenPort)},
			[2]string{"identity", ui.Fingerprint(identity.Public)},
		)
	} else {
		fields = append(fields, [2]string{"node", "anonymous (dial only)"})
	}
	if peerPort != 0 {
		fields = append(fields, [2]string{"talking to", "node " + strconv.Itoa(peerPort)})
	}
	ui.Header("onion-messaging", fields)

	if listenPort != 0 {
		if err := registry.Register(listenPort, identity.Public); err != nil {
			fatal("couldn't register port %d: %v", listenPort, err)
		}
	}

	var ln net.Listener
	if listenPort != 0 {
		ln, err = net.Listen("tcp", utils.AddrFromPort(listenPort))
		if err != nil {
			fatal("couldn't listen on port %d: %v", listenPort, err)
		}
		ui.Info("listening on %s", utils.AddrFromPort(listenPort))
	}

	if peerPort == 0 {
		ui.Info("waiting for messages · Ctrl+C to quit")
		n.Serve(ln)
		return
	}

	if ln != nil {
		go n.Serve(ln)
	}

	sess, err := n.Dial(waitForPeer(peerPort))
	if err != nil {
		fatal("%v", err)
	}
	defer sess.Close()

	ui.Info("type a message and press Enter · Ctrl+D to quit")
	ui.Divider()

	if err := node.SendLines(sess, os.Stdin); err != nil {
		ui.Error("couldn't read input: %v", err)
	}
	ui.Info("bye")
}
