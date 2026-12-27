package keyexchange

import (
	"fmt"
	"net"
	"usman-faisal/onion-messaging/internal/trace"
	"usman-faisal/onion-messaging/internal/transport"

	"github.com/flynn/noise"
)

type Session struct {
	conn       net.Conn
	send       *noise.CipherState
	recv       *noise.CipherState
	CircuitID  uint16
	PeerStatic []byte //public key
}

func (s *Session) Send(b []byte) error {
	ct, err := s.send.Encrypt(nil, nil, b)
	if err != nil {
		return fmt.Errorf("encrypt message: %w", err)
	}
	s.traceLayer("encrypt", b, ct)

	return transport.WriteFrame(s.conn, &transport.Cell{
		CircuitID: s.CircuitID,
		C:         transport.CmdRelay,
		Payload:   ct,
	})
}

func (s *Session) Receive() ([]byte, error) {
	cell, err := transport.ReadFrame(s.conn)
	if err != nil {
		return nil, fmt.Errorf("read message: %w", err)
	}
	return s.Decrypt(cell.Payload)
}

func (s *Session) Decrypt(ct []byte) ([]byte, error) {
	pt, err := s.recv.Decrypt(nil, nil, ct)
	if err != nil {
		return nil, err
	}
	s.traceLayer("decrypt", pt, ct)
	return pt, nil
}

func (s *Session) traceLayer(kind string, plaintext, ciphertext []byte) {
	m, err := transport.UnwrapMessage(plaintext)
	if err != nil {
		return
	}
	in, out := m.Message, ciphertext
	if kind == "decrypt" {
		in, out = out, in
	}
	trace.Layer(kind, s.PeerStatic, m.MessageType.String(), in, out)
}

func (s *Session) Close() error {
	return s.conn.Close()
}
