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

func (s *Session) Send(m transport.Message, command transport.Command) error {
	plaintext, err := transport.WrapMessage(m.Message, m.MessageType)
	if err != nil {
		return fmt.Errorf("wrap message: %w", err)
	}

	ct, err := s.send.Encrypt(nil, nil, plaintext)
	if err != nil {
		return fmt.Errorf("encrypt message: %w", err)
	}

	return transport.WriteFrame(s.conn, &transport.Cell{
		CircuitID: s.CircuitID,
		C:         command,
		Payload:   ct,
	})
}

func (s *Session) SendBytes(m []byte, command transport.Command) error {
	ct, err := s.send.Encrypt(nil, nil, m)
	if err != nil {
		return fmt.Errorf("encrypt message: %w", err)
	}

	return transport.WriteFrame(s.conn, &transport.Cell{
		CircuitID: s.CircuitID,
		C:         command,
		Payload:   ct,
	})
}
func (s *Session) Recieve() (transport.Message, error) {
	cell, err := transport.ReadFrame(s.conn)
	if err != nil {
		return transport.Message{}, fmt.Errorf("read message: %w", err)
	}
	// if cell.C != transport.CmdRelay {
	// 	return transport.Message{}, fmt.Errorf("expected relay cell, got command %d", cell.C)
	// }

	plaintext, err := s.recv.Decrypt(nil, nil, cell.Payload)
	if err != nil {
		return transport.Message{}, fmt.Errorf("decrypt message: %w", err)
	}

	m, err := transport.UnwrapMessage(plaintext)
	if err != nil {
		return transport.Message{}, fmt.Errorf("unwrap message: %w", err)
	}

	return m, nil
}
func (s *Session) RecieveBytes() ([]byte, error) {
	cell, err := transport.ReadFrame(s.conn)
	if err != nil {
		return make([]byte, 0), fmt.Errorf("read message: %w", err)
	}
	// if cell.C != transport.CmdRelay {
	// 	return transport.Message{}, fmt.Errorf("expected relay cell, got command %d", cell.C)
	// }

	plaintext, err := s.recv.Decrypt(nil, nil, cell.Payload)
	if err != nil {
		return make([]byte, 0), fmt.Errorf("decrypt message: %w", err)
	}

	return plaintext, nil
}

func (s *Session) Decrypt(ct []byte) []byte {
	plaintext, _ := s.recv.Decrypt(nil, nil, ct)

	return plaintext
}
func (s *Session) Encrypt(plaintext []byte) []byte {
	ct, _ := s.recv.Encrypt(nil, nil, plaintext)

	return ct
}

func (s *Session) Close() error {
	return s.conn.Close()
}
