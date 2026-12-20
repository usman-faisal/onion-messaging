package node

import (
	"errors"
	"io"
	"log"
	"net"

	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/registry"
)

func (n *Node) Serve(ln net.Listener, node registry.Node) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		go n.handleInbound(conn, node)
	}
}

func (n *Node) handleInbound(conn net.Conn, node registry.Node) {
	defer conn.Close()

	sess, err := keyexchange.Respond(conn, n.identity, node)
	if err != nil {
		log.Printf("handshake with %s failed: %v", conn.RemoteAddr(), err)
		return
	}

	receiveLoop(sess)
}

func receiveLoop(sess *keyexchange.Session) {
	for {
		msg, err := sess.Recieve()
		if err != nil {
			if errors.Is(err, io.EOF) {
				log.Println("peer disconnected")
			} else {
				log.Printf("failed to receive message: %v", err)
			}
			return
		}
		log.Printf("Received: %s", msg.Message)
	}
}
