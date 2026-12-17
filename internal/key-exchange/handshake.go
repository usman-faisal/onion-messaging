package keyexchange

import (
	"crypto/rand"
	"fmt"
	"log"
	"net"
	"usman-faisal/onion-messaging/shared"

	"github.com/flynn/noise"
)

var suite = noise.NewCipherSuite(noise.DH25519, noise.CipherChaChaPoly, noise.HashBLAKE2s)

type Session struct {
	conn       net.Conn
	send       *noise.CipherState
	recv       *noise.CipherState
	PeerStatic []byte //public key
}

// new public key
func NewIdentity() (noise.DHKey, error) {
	return suite.GenerateKeypair(rand.Reader)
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

func InitiateHandShake(conn net.Conn, identity noise.DHKey) (*Session, error) {
	hs, err := newHandshakeState(identity, true)
	if err != nil {
		return nil, fmt.Errorf("create handshake state: %w", err)
	}

	// handshake # 1
	msg, _, _, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 1: %w", err)
	}
	if err := shared.WriteFrame(conn, shared.MsgHandshakeInit, msg); err != nil {
		return nil, fmt.Errorf("send handshake msg 1: %w", err)
	}

	// handshake # 2
	frame, err := shared.ReadFrame(conn)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 2: %w", err)
	}
	if frame.MessageType != shared.MsgHandshakeResp {
		return nil, fmt.Errorf("expected handshake response, got type %d", frame.MessageType)
	}
	if _, _, _, err := hs.ReadMessage(nil, frame.Message); err != nil {
		return nil, fmt.Errorf("handshake msg 2: %w", err)
	}

	// handshake # 3
	msg, cs1, cs2, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 3: %w", err)
	}
	if err := shared.WriteFrame(conn, shared.MsgHandshakeComplete, msg); err != nil {
		return nil, fmt.Errorf("send handshake msg 3: %w", err)
	}

	return &Session{conn: conn, send: cs1, recv: cs2, PeerStatic: hs.PeerStatic()}, nil
}

func Respond(conn net.Conn, identity noise.DHKey) (*Session, error) {
	hs, err := newHandshakeState(identity, false)
	if err != nil {
		return nil, fmt.Errorf("create handshake state: %w", err)
	}

	// handshake # 1
	frame, err := shared.ReadFrame(conn)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 1: %w", err)
	}
	if frame.MessageType != shared.MsgHandshakeInit {
		return nil, fmt.Errorf("expected handshake init, got type %d", frame.MessageType)
	}
	if _, _, _, err := hs.ReadMessage(nil, frame.Message); err != nil {
		return nil, fmt.Errorf("handshake msg 1: %w", err)
	}

	// handshake # 2
	msg, _, _, err := hs.WriteMessage(nil, nil)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 2: %w", err)
	}
	if err := shared.WriteFrame(conn, shared.MsgHandshakeResp, msg); err != nil {
		return nil, fmt.Errorf("send handshake msg 2: %w", err)
	}

	// handshake # 3
	frame, err = shared.ReadFrame(conn)
	if err != nil {
		return nil, fmt.Errorf("read handshake msg 3: %w", err)
	}
	if frame.MessageType != shared.MsgHandshakeComplete {
		return nil, fmt.Errorf("expected handshake complete, got type %d", frame.MessageType)
	}

	_, cs1, cs2, err := hs.ReadMessage(nil, frame.Message)
	if err != nil {
		return nil, fmt.Errorf("handshake msg 3: %w", err)
	}

	return &Session{
		conn:       conn,
		send:       cs2,
		recv:       cs1,
		PeerStatic: hs.PeerStatic(),
	}, nil
}

func (s *Session) Send(plaintext []byte) error {
	ct, err := s.send.Encrypt(nil, nil, plaintext)
	if err != nil {
		return fmt.Errorf("encrypt message: %w", err)
	}

	return shared.WriteFrame(s.conn, shared.MsgTransport, ct)
}

func (s *Session) Recieve() ([]byte, error) {
	ct, err := shared.ReadFrame(s.conn)
	if err != nil {
		return nil, fmt.Errorf("read message: %w", err)
	}
	log.Println("recieved in recieve", ct)

	plaintext, err := s.recv.Decrypt(nil, nil, ct.Message)

	if err != nil {
		return nil, fmt.Errorf("decrypt message: %w", err)
	}

	return plaintext, nil
}
