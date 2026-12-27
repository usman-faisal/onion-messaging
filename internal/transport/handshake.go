package transport

import (
	"encoding/binary"
	"fmt"
)

const (
	DestPortSize        = 2
	LenghtSize          = 2
	HandshakeHeaderSize = DestPortSize + LenghtSize
)

type HandshakeMsg struct {
	DestPort uint16
	HsMsg    []byte
}

func WrapHandshakeMessage(destPort uint16, hsMsg []byte) []byte {
	b := make([]byte, HandshakeHeaderSize+len(hsMsg))
	binary.BigEndian.PutUint16(b, destPort)
	binary.BigEndian.PutUint16(b[DestPortSize:], uint16(len(hsMsg)))
	copy(b[HandshakeHeaderSize:], hsMsg)
	return b
}

func UnwrapHandshakeMessage(b []byte) (HandshakeMsg, error) {
	if len(b) < HandshakeHeaderSize {
		return HandshakeMsg{}, fmt.Errorf("handshake message is %d bytes, need at least %d", len(b), HandshakeHeaderSize)
	}

	destPort := binary.BigEndian.Uint16(b)
	length := int(binary.BigEndian.Uint16(b[DestPortSize:]))

	if len(b) < HandshakeHeaderSize+length {
		return HandshakeMsg{}, fmt.Errorf("handshake message claims %d bytes, has %d", length, len(b)-HandshakeHeaderSize)
	}

	return HandshakeMsg{
		DestPort: destPort,
		HsMsg:    b[HandshakeHeaderSize : HandshakeHeaderSize+length],
	}, nil
}
