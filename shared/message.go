package shared

import (
	"encoding/binary"
	"fmt"
	"io"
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

func WriteFrame(w io.Writer, messageType MessageType, payload []byte) error {
	frame, err := WrapMessage(payload, messageType)
	if err != nil {
		return err
	}
	_, err = w.Write(frame)
	return err
}

func ReadFrame(r io.Reader) (Message, error) {
	var header [headerLen]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return Message{}, err
	}

	length := binary.BigEndian.Uint16(header[1:3])
	payload := make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return Message{}, err
	}

	return Message{MessageType: MessageType(header[0]), Message: payload}, nil
}
