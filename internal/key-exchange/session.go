package keyexchange

import (
	"fmt"
	"net"
	"usman-faisal/onion-messaging/shared/transport"

	"github.com/flynn/noise"
)

type Session struct {
	conn       net.Conn
	send       *noise.CipherState
	recv       *noise.CipherState
	PeerStatic []byte //public key
}

func (s *Session) Send(plaintext []byte, src uint16, dest uint16) error {
	ct, err := s.send.Encrypt(nil, nil, plaintext)
	if err != nil {
		return fmt.Errorf("encrypt message: %w", err)
	}

	return transport.WriteFrame(s.conn, &transport.Cell{
		M: transport.Message{
			MessageType: transport.MsgTransport,
			Message:     ct,
		},
		CircuitID: 1,
		Src:       src,
		Dest:      dest,
	})
}

func (s *Session) Recieve() ([]byte, error) {
	ct, err := transport.ReadFrame(s.conn)
	if err != nil {
		return nil, fmt.Errorf("read message: %w", err)
	}
	if ct.M.MessageType != transport.MsgTransport {
		return nil, fmt.Errorf("read message: %w", err)
	}

	plaintext, err := s.recv.Decrypt(nil, nil, ct.M.Message)

	if err != nil {
		return nil, fmt.Errorf("decrypt message: %w", err)
	}

	return plaintext, nil
}
