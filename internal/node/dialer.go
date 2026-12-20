package node

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"time"

	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/registry"
	"usman-faisal/onion-messaging/internal/ui"
	utils "usman-faisal/onion-messaging/shared"
	"usman-faisal/onion-messaging/shared/transport"
)

func (n *Node) Dial(node registry.Node) (*keyexchange.Session, error) {
	addr := utils.AddrFromPort(node.Port)
	conn := dialWithRetry(node.Port, addr)

	sess, err := keyexchange.InitiateHandshake(conn, node.StaticPub)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("handshake with node %d failed: %w", node.Port, err)
	}

	ui.Success("connected to node %d · encrypted with Noise NK", node.Port)
	return sess, nil
}

func dialWithRetry(port int, addr string) net.Conn {
	// only for dev, keeps retrying
	waiting := false
	for {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			return conn
		}
		if !waiting {
			ui.Info("node %d isn't answering yet, retrying every second…", port)
			waiting = true
		}
		time.Sleep(1 * time.Second)
	}
}

func SendLines(sess *keyexchange.Session, r io.Reader) error {
	scanner := bufio.NewScanner(r)
	ui.Prompt()
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			ui.ClearInput()
			ui.Prompt()
			continue
		}

		if err := sess.Send(transport.Message{MessageType: transport.MsgTransport, Message: []byte(line)}); err != nil {
			ui.ClearInput()
			ui.Error("couldn't send: %v", err)
		} else {
			ui.Outgoing(line)
		}
		ui.Prompt()
	}
	ui.EndPrompt()

	return scanner.Err()
}
