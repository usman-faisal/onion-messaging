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

func InitiateHandshake(conn net.Conn, identity noise.DHKey, src uint16, dest uint16) (*Session, error) {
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
	if err := transport.WriteFrame(conn, &transport.Cell{
		M: transport.Message{
			MessageType: transport.MsgHandshakeInit,
			Message:     msg,
		},
		CircuitID: circID,
		Src:       src,
		Dest:      dest,
	}); err != nil {
		return nil, fmt.Errorf("send handshake msg 1: %w", err)
	}

	// handshake # 2
	frame, err := transport.ReadFrame(conn)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 2: %w", err)
	}
	if frame.M.MessageType != transport.MsgHandshakeResp {
		return nil, fmt.Errorf("expected handshake response, got type %d", frame.M.MessageType)
	}
	if frame.CircuitID != circID {
		return nil, fmt.Errorf("failed to negotiate a circ id, proposed: %d recieved: %d", circID, frame.CircuitID)
	}
	if _, _, _, err := hs.ReadMessage(nil, frame.M.Message); err != nil {
		return nil, fmt.Errorf("handshake msg 2: %w", err)
	}

	// handshake # 3
	msg, cs1, cs2, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 3: %w", err)
	}
	if err := transport.WriteFrame(conn, &transport.Cell{
		M: transport.Message{
			MessageType: transport.MsgHandshakeComplete,
			Message:     msg,
		},
		CircuitID: circID,
		Src:       src,
		Dest:      dest,
	}); err != nil {
		return nil, fmt.Errorf("send handshake msg 3: %w", err)
	}

	return &Session{conn: conn, send: cs1, recv: cs2, CircuitID: circID, Src: src, Dest: dest, PeerStatic: hs.PeerStatic()}, nil
}

func Respond(conn net.Conn, identity noise.DHKey) (*Session, error) {
	hs, err := newHandshakeState(identity, false)
	if err != nil {
		return nil, fmt.Errorf("create handshake state: %w", err)
	}

	// handshake # 1
	frame, err := transport.ReadFrame(conn)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 1: %w", err)
	}
	if frame.M.MessageType != transport.MsgHandshakeInit {
		return nil, fmt.Errorf("expected handshake init, got type %d", frame.M.MessageType)
	}
	if _, _, _, err := hs.ReadMessage(nil, frame.M.Message); err != nil {
		return nil, fmt.Errorf("handshake msg 1: %w", err)
	}

	// handshake # 2
	msg, _, _, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 2: %w", err)
	}
	if err := transport.WriteFrame(conn, &transport.Cell{
		M: transport.Message{
			MessageType: transport.MsgHandshakeResp,
			Message:     msg,
		},
		CircuitID: frame.CircuitID,
		Src:       frame.Dest,
		Dest:      frame.Src,
	}); err != nil {
		return nil, fmt.Errorf("send handshake msg 2: %w", err)
	}

	// handshake # 3
	frame, err = transport.ReadFrame(conn)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 3: %w", err)
	}
	if frame.M.MessageType != transport.MsgHandshakeComplete {
		return nil, fmt.Errorf("expected handshake complete, got type %d", frame.M.MessageType)
	}

	_, cs1, cs2, err := hs.ReadMessage(nil, frame.M.Message)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 3: %w", err)
	}

	return &Session{
		conn:       conn,
		send:       cs2,
		recv:       cs1,
		CircuitID:  frame.CircuitID,
		Src:        frame.Dest,
		Dest:       frame.Src,
		PeerStatic: hs.PeerStatic(),
	}, nil
}
