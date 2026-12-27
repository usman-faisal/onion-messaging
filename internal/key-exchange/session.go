package keyexchange

import (
	"fmt"
	"net"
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
	return s.recv.Decrypt(nil, nil, ct)
}

func (s *Session) Close() error {
	return s.conn.Close()
}
