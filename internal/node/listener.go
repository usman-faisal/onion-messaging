package node

import (
	"errors"
	"log"
	"net"

	"usman-faisal/onion-messaging/internal/circuit"
	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/registry"
	"usman-faisal/onion-messaging/internal/transport"
)

func (n *Node) Serve(ln net.Listener) {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return
			}
			log.Printf("failed to accept connection: %v", err)
			continue
		}

		go n.handleInbound(conn)
	}
}

func (n *Node) handleExtend(c *circuit.CircuitRoute, data []byte) error {
	hsMsg, err := transport.UnwrapHandshakeMessage(data)
	if err != nil {
		return err
	}

	port := hsMsg.DestPort
	next, err := net.Dial("tcp", registry.Addr(int(port)))
	if err != nil {
		return err
	}

	cid := keyexchange.GenCircuitID()
	if err := keyexchange.WriteHandshake(next, cid, transport.MsgHandshakeInit, hsMsg.HsMsg); err != nil {
		next.Close()
		return err
	}
	_, reply, err := keyexchange.ReadHandshake(next, transport.MsgHandshakeResp)
	if err != nil {
		next.Close()
		return err
	}

	c.Next = &circuit.CircuitKey{Conn: next, CircuitID: cid}
	n.circuits.Append(c.Next, c)
	go n.handleInbound(next)

	return c.Session.Send(transport.Message{
		MessageType: transport.MsgHandshakeResp,
		Message:     reply,
	}, transport.CmdRelay)
}

func (n *Node) handleInbound(conn net.Conn) {
	defer conn.Close()
	for {
		cell, err := transport.ReadFrame(conn)
		if err != nil {
			log.Printf("something went wrong reading the frame %e", err)
			return
		}
		switch cell.C {
		case transport.CmdRelay:
			c := n.circuits.Lookup(&circuit.CircuitKey{Conn: conn, CircuitID: cell.CircuitID})
			if c == nil {
				log.Printf("unknown circuit %d", cell.CircuitID)
				continue
			}

			targetKey := circuit.CircuitKey{Conn: conn, CircuitID: cell.CircuitID}

			// came from next send backward
			if c.Next != nil && *c.Next == targetKey {
				c.Session.Send(transport.Message{
					MessageType: transport.MsgTransport,
					Message:     cell.Payload,
				}, transport.CmdRelay)
				continue
			}

			// peel and then send forward
			plaintext := c.Session.Decrypt(cell.Payload)

			m, _ := transport.UnwrapMessage(plaintext)

			switch m.MessageType {
			case transport.MsgExtend:
				n.handleExtend(c, m.Message)

			case transport.MsgTransport:
				if c.Next == nil {
					log.Printf("received: %s", m.Message) // last hop
					continue
				}
				if err := transport.WriteFrame(c.Next.Conn, &transport.Cell{
					CircuitID: c.Next.CircuitID,
					C:         transport.CmdRelay,
					Payload:   m.Message,
				}); err != nil {
					log.Printf("relay forward: %v", err)
					return
				}
			}
		case transport.CmdHandshake:
			sess, err := keyexchange.Respond(conn, n.identity, cell)
			if err != nil {
				log.Printf("handshake with %s failed: %v", conn.RemoteAddr(), err)
				return
			}
			cKey := circuit.CircuitKey{Conn: conn, CircuitID: sess.CircuitID}
			c := circuit.CircuitRoute{Session: sess}
			n.circuits.Append(&cKey, &c)
		}
	}
}
