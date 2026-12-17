package shared

import (
	"encoding/binary"
	"errors"
)

type Message struct {
	MessageType MessageType // 1 byte
	Message     []byte
}

func WrapMessage(message []byte, messageType MessageType) ([]byte, error) {
	msgLen := len(message)
	if msgLen > 65535 {
		return nil, errors.New("payload exceeds max Noise message size (65535)")
	}

	buf := make([]byte, 3+msgLen)
	buf[0] = byte(messageType)

	binary.BigEndian.PutUint16(buf[1:3], uint16(msgLen))

	copy(buf[3:], message)

	return buf, nil
}

func UnwrapMessage(b []byte) Message {
	messageType := MessageType(b[0])

	length := binary.BigEndian.Uint16(b[1:3])

	payload := make([]byte, length)
	copy(payload, b[3:3+int(length)])

	return Message{
		Message:     payload,
		MessageType: messageType,
	}
}
