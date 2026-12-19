package transport

import (
	"fmt"
)

const (
	MessageTypeSize   = 1
	MessageHeaderSize = MessageTypeSize
)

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

	buf := make([]byte, MessageHeaderSize+msgLen)
	buf[0] = byte(messageType)

	copy(buf[1:], message)

	return buf, nil
}

func UnwrapMessage(b []byte) (Message, error) {
	if len(b) < MessageHeaderSize {
		return Message{}, fmt.Errorf("message is %d bytes, need at least %d", len(b), MessageHeaderSize)
	}

	return Message{
		MessageType: MessageType(b[0]),
		Message:     b[MessageHeaderSize:],
	}, nil
}
