package node

import (
	"errors"
	"io"
	"net"

	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/ui"
)

func (n *Node) Serve(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			ui.Error("couldn't accept a connection: %v", err)
			continue
		}

		go n.handleInbound(conn)
	}
}

func (n *Node) handleInbound(conn net.Conn) {
	defer conn.Close()

	sess, err := keyexchange.Respond(conn, n.identity)
	if err != nil {
		ui.Warn("rejected a connection: handshake failed (%v)", err)
		return
	}

	ui.Success("someone connected · they stay anonymous to you")
	receiveLoop(sess)
}

func receiveLoop(sess *keyexchange.Session) {
	for {
		msg, err := sess.Recieve()
		if err != nil {
			if errors.Is(err, io.EOF) {
				ui.Info("peer left")
			} else {
				ui.Error("lost the connection: %v", err)
			}
			return
		}
		ui.Incoming(string(msg.Message))
	}
}
