package keyexchange

import (
	"crypto/rand"
	"fmt"
	mathrand "math/rand/v2"
	"net"
	"usman-faisal/onion-messaging/internal/trace"
	"usman-faisal/onion-messaging/internal/transport"

	"github.com/flynn/noise"
)

var suite = noise.NewCipherSuite(noise.DH25519, noise.CipherChaChaPoly, noise.HashBLAKE2s)

func GenCircuitID() uint16 {
	return uint16(mathrand.Uint32())
}

func NewHandshakeState(identity noise.DHKey, peerStatic []byte, initiator bool) (*noise.HandshakeState, error) {
	return noise.NewHandshakeState(noise.Config{
		CipherSuite:   suite,
		Random:        rand.Reader,
		Pattern:       noise.HandshakeNK,
		Initiator:     initiator,
		StaticKeypair: identity,
		PeerStatic:    peerStatic,
	})
}

func InitiateHandshake(conn net.Conn, peerStatic []byte) (*Session, error) {
	hs, err := NewHandshakeState(noise.DHKey{}, peerStatic, true)
	if err != nil {
		return nil, fmt.Errorf("create handshake state: %w", err)
	}

	circID := GenCircuitID()

	// handshake # 1
	trace.Emit(trace.Event{Kind: "handshake", Key: trace.Fingerprint(peerStatic)})
	msg, _, _, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 1: %w", err)
	}
	if err := WriteHandshake(conn, circID, transport.MsgHandshakeInit, msg); err != nil {
		return nil, fmt.Errorf("send handshake msg 1: %w", err)
	}

	// handshake # 2
	frame, hm, err := ReadHandshake(conn, transport.MsgHandshakeResp)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 2: %w", err)
	}
	if frame.CircuitID != circID {
		return nil, fmt.Errorf("failed to negotiate a circ id, proposed: %d recieved: %d", circID, frame.CircuitID)
	}

	_, cs1, cs2, err := hs.ReadMessage(nil, hm)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 2: %w", err)
	}

	trace.Conn(conn, trace.Event{Kind: "session", Circuit: circID, Key: trace.Fingerprint(peerStatic)})
	return &Session{conn: conn, send: cs1, recv: cs2, CircuitID: circID, PeerStatic: peerStatic}, nil
}

func Respond(conn net.Conn, identity noise.DHKey, cell transport.Cell) (*Session, error) {
	hs, err := NewHandshakeState(identity, nil, false)
	if err != nil {
		return nil, fmt.Errorf("create handshake state: %w", err)
	}

	// handshake # 1
	m, err := transport.UnwrapMessage(cell.Payload)
	if err != nil {
		return nil, fmt.Errorf("unwrap handshake msg 1: %w", err)
	}
	if m.MessageType != transport.MsgHandshakeInit {
		return nil, fmt.Errorf("expected handshake init, got type %d", m.MessageType)
	}
	if _, _, _, err := hs.ReadMessage(nil, m.Message); err != nil {
		return nil, fmt.Errorf("handshake msg 1: %w", err)
	}

	// handshake # 2
	msg, cs1, cs2, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 2: %w", err)
	}
	if err := WriteHandshake(conn, cell.CircuitID, transport.MsgHandshakeResp, msg); err != nil {
		return nil, fmt.Errorf("send handshake msg 2: %w", err)
	}

	trace.Conn(conn, trace.Event{Kind: "session", Circuit: cell.CircuitID})
	return &Session{
		conn:      conn,
		send:      cs2,
		recv:      cs1,
		CircuitID: cell.CircuitID,
	}, nil
}

func WriteHandshake(conn net.Conn, circID uint16, msgType transport.MessageType, msg []byte) error {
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

func ReadHandshake(conn net.Conn, want transport.MessageType) (transport.Cell, []byte, error) {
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
