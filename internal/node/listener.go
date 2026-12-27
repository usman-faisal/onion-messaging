package node

import (
	"errors"
	"log"
	"net"

	"usman-faisal/onion-messaging/internal/circuit"
	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
	"usman-faisal/onion-messaging/internal/registry"
	"usman-faisal/onion-messaging/internal/trace"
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

		trace.Conn(conn, trace.Event{Kind: "accept"})
		go n.handleInbound(conn)
	}
}

func (n *Node) handleExtend(c *circuit.CircuitRoute, data []byte) error {
	hsMsg, err := transport.UnwrapHandshakeMessage(data)
	if err != nil {
		return err
	}

	port := hsMsg.DestPort
	trace.Emit(trace.Event{Kind: "extend", Circuit: c.Session.CircuitID, Dest: int(port)})
	next, err := net.Dial("tcp", registry.Addr(int(port)))
	if err != nil {
		return err
	}

	trace.Conn(next, trace.Event{Kind: "dial", Dest: int(port)})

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
	trace.Conn(next, trace.Event{Kind: "route", Circuit: c.Session.CircuitID, Next: cid, Dest: int(port)})
	go n.handleInbound(next)

	b, err := transport.WrapMessage(reply, transport.MsgHandshakeResp)
	if err != nil {
		return err
	}
	return c.Session.Send(b)
}

func (n *Node) handleInbound(conn net.Conn) {
	defer func() {
		trace.Conn(conn, trace.Event{Kind: "close"})
		conn.Close()
	}()
	for {
		cell, err := transport.ReadFrame(conn)
		if err != nil {
			log.Printf("something went wrong reading the frame %v", err)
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
				trace.Emit(trace.Event{Kind: "backward", Circuit: cell.CircuitID, Next: c.Session.CircuitID})
				b, err := transport.WrapMessage(cell.Payload, transport.MsgTransport)
				if err != nil {
					log.Printf("relay backward: %v", err)
					return
				}
				if err := c.Session.Send(b); err != nil {
					log.Printf("relay backward: %v", err)
					return
				}
				continue
			}

			// peel and then send forward
			plaintext, err := c.Session.Decrypt(cell.Payload)
			if err != nil {
				log.Printf("failed to decrypt: %v", err)
				return
			}

			m, err := transport.UnwrapMessage(plaintext)
			if err != nil {
				log.Printf("failed to unwrap message: %v", err)
				return
			}

			switch m.MessageType {
			case transport.MsgExtend:
				if err := n.handleExtend(c, m.Message); err != nil {
					log.Printf("failed to extend: %v", err)
					return
				}

			case transport.MsgTransport:
				if c.Next == nil {
					trace.Emit(trace.Event{Kind: "deliver", Circuit: cell.CircuitID, Text: string(m.Message)})
					log.Printf("received: %s", m.Message) // last hop
					continue
				}
				trace.Emit(trace.Event{Kind: "forward", Circuit: cell.CircuitID, Next: c.Next.CircuitID})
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
