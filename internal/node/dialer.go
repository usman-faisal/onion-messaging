package node

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"time"

	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/registry"
	utils "usman-faisal/onion-messaging/shared"
	"usman-faisal/onion-messaging/shared/transport"
)

func (n *Node) Dial(node registry.Node) (*keyexchange.Session, error) {
	addr := utils.AddrFromPort(node.Port)
	conn := dialWithRetry(addr)
	log.Println("connected to peer on", addr)

	sess, err := keyexchange.InitiateHandshake(conn, n.identity, node)
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("handshake with peer on %s failed: %w", addr, err)
	}

	return sess, nil
}

func dialWithRetry(addr string) net.Conn {
	// only for dev, keeps retrying
	for {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			return conn
		}
		log.Printf("could not reach peer, retrying in 1s: %v", err)
		time.Sleep(1 * time.Second)
	}
}

func SendLines(sess *keyexchange.Session, r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		b := []byte(scanner.Text() + "\n")
		if err := sess.Send(transport.Message{MessageType: transport.MsgTransport, Message: b}); err != nil {
			log.Printf("failed to send message: %v", err)
		}
	}

	return scanner.Err()
}
