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
	"usman-faisal/onion-messaging/internal/trace"
	"usman-faisal/onion-messaging/internal/transport"
)

func (n *Node) Dial(node registry.Node) (*keyexchange.Session, error) {
	addr := registry.Addr(node.Port)
	conn := dialWithRetry(addr)
	trace.Conn(conn, trace.Event{Kind: "dial", Dest: node.Port})
	log.Println("connected to peer on", addr)

	sess, err := keyexchange.InitiateHandshake(conn, node.StaticPub)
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

func SendLines(sess *keyexchange.Session, hops []hop, r io.Reader) error {
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		b := []byte(scanner.Text() + "\n")
		trace.Emit(trace.Event{Kind: "typed", Text: scanner.Text()})
		m, err := transport.WrapMessage(b, transport.MsgTransport)
		if err != nil {
			return err
		}
		msg := buildMsg(m, hops, transport.MsgTransport, len(hops)-1)
		if err := sess.Send(msg); err != nil {
			log.Printf("failed to send message: %v", err)
		}
	}

	return scanner.Err()
}
