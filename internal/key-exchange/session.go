package keyexchange

import (
	"fmt"
	"net"
	"usman-faisal/onion-messaging/shared"

	"github.com/flynn/noise"
)

type Session struct {
	conn       net.Conn
	send       *noise.CipherState
	recv       *noise.CipherState
	PeerStatic []byte //public key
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
	if ct.MessageType != shared.MsgTransport {
		return nil, fmt.Errorf("read message: %w", err)
	}

	plaintext, err := s.recv.Decrypt(nil, nil, ct.Message)

	if err != nil {
		return nil, fmt.Errorf("decrypt message: %w", err)
	}

	return plaintext, nil
}
