package transport

import (
	"encoding/binary"
	"fmt"
)

const headerLen = 3

const MaxMessageLen = 65535

type Message struct {
	MessageType MessageType // 1 byte
	Message     []byte
}

func WrapMessage(message []byte, messageType MessageType) ([]byte, error) {
	msgLen := len(message)
	if msgLen > MaxMessageLen {
		return nil, fmt.Errorf("payload is %d bytes, max is %d", msgLen, MaxMessageLen)
	}

	buf := make([]byte, headerLen+msgLen)
	buf[0] = byte(messageType)

	binary.BigEndian.PutUint16(buf[1:3], uint16(msgLen))

	copy(buf[3:], message)

	return buf, nil
}

func UnwrapMessage(b []byte) Message {
	messageType := MessageType(b[0])

	length := binary.BigEndian.Uint16(b[1:3])

	payload := make([]byte, length)
	copy(payload, b[headerLen:headerLen+int(length)])

	return Message{
		Message:     payload,
		MessageType: messageType,
	}
}
