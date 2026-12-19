package keyexchange

import (
	"crypto/rand"
	"fmt"
	mathrand "math/rand/v2"
	"net"
	"usman-faisal/onion-messaging/shared/transport"

	"github.com/flynn/noise"
)

var suite = noise.NewCipherSuite(noise.DH25519, noise.CipherChaChaPoly, noise.HashBLAKE2s)

// new public key, need to persist on disk
func NewIdentity() (noise.DHKey, error) {
	return suite.GenerateKeypair(rand.Reader)
}

func GenCircuitID() uint16 {
	return uint16(mathrand.Uint32())
}

func newHandshakeState(identity noise.DHKey, initiator bool) (*noise.HandshakeState, error) {
	return noise.NewHandshakeState(noise.Config{
		CipherSuite:   suite,
		Random:        rand.Reader,
		Pattern:       noise.HandshakeXX,
		Initiator:     initiator,
		StaticKeypair: identity,
	})
}

func InitiateHandshake(conn net.Conn, identity noise.DHKey) (*Session, error) {
	hs, err := newHandshakeState(identity, true)
	if err != nil {
		return nil, fmt.Errorf("create handshake state: %w", err)
	}

	circID := GenCircuitID()

	// handshake # 1
	msg, _, _, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 1: %w", err)
	}
	if err := writeHandshake(conn, circID, transport.MsgHandshakeInit, msg); err != nil {
		return nil, fmt.Errorf("send handshake msg 1: %w", err)
	}

	// handshake # 2
	frame, hm, err := readHandshake(conn, transport.MsgHandshakeResp)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 2: %w", err)
	}
	if frame.CircuitID != circID {
		return nil, fmt.Errorf("failed to negotiate a circ id, proposed: %d recieved: %d", circID, frame.CircuitID)
	}
	if _, _, _, err := hs.ReadMessage(nil, hm); err != nil {
		return nil, fmt.Errorf("handshake msg 2: %w", err)
	}

	// handshake # 3
	msg, cs1, cs2, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 3: %w", err)
	}
	if err := writeHandshake(conn, circID, transport.MsgHandshakeComplete, msg); err != nil {
		return nil, fmt.Errorf("send handshake msg 3: %w", err)
	}

	return &Session{conn: conn, send: cs1, recv: cs2, CircuitID: circID, PeerStatic: hs.PeerStatic()}, nil
}

func Respond(conn net.Conn, identity noise.DHKey) (*Session, error) {
	hs, err := newHandshakeState(identity, false)
	if err != nil {
		return nil, fmt.Errorf("create handshake state: %w", err)
	}

	// handshake # 1
	frame, hm, err := readHandshake(conn, transport.MsgHandshakeInit)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 1: %w", err)
	}
	if _, _, _, err := hs.ReadMessage(nil, hm); err != nil {
		return nil, fmt.Errorf("handshake msg 1: %w", err)
	}

	// handshake # 2
	msg, _, _, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 2: %w", err)
	}
	if err := writeHandshake(conn, frame.CircuitID, transport.MsgHandshakeResp, msg); err != nil {
		return nil, fmt.Errorf("send handshake msg 2: %w", err)
	}

	// handshake # 3
	frame, hm, err = readHandshake(conn, transport.MsgHandshakeComplete)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 3: %w", err)
	}

	_, cs1, cs2, err := hs.ReadMessage(nil, hm)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 3: %w", err)
	}

	return &Session{
		conn:       conn,
		send:       cs2,
		recv:       cs1,
		CircuitID:  frame.CircuitID,
		PeerStatic: hs.PeerStatic(),
	}, nil
}

func writeHandshake(conn net.Conn, circID uint16, msgType transport.MessageType, msg []byte) error {
	payload, err := transport.WrapMessage(msg, msgType)
	if err != nil {
		return err
	}

	return transport.WriteFrame(conn, &transport.Cell{
		CircuitID: circID,
		C:         transport.CmdHandshake,
		Payload:   payload,
	})
}

func readHandshake(conn net.Conn, want transport.MessageType) (transport.Cell, []byte, error) {
	cell, err := transport.ReadFrame(conn)
	if err != nil {
		return transport.Cell{}, nil, err
	}
	if cell.C != transport.CmdHandshake {
		return transport.Cell{}, nil, fmt.Errorf("expected handshake cell, got command %d", cell.C)
	}

	m, err := transport.UnwrapMessage(cell.Payload)
	if err != nil {
		return transport.Cell{}, nil, err
	}
	if m.MessageType != want {
		return transport.Cell{}, nil, fmt.Errorf("expected message type %d, got %d", want, m.MessageType)
	}

	return cell, m.Message, nil
}
