package transport

import (
	"encoding/binary"
	"io"

	"usman-faisal/onion-messaging/internal/trace"
)

func WriteFrame(w io.Writer, c *Cell) error {
	frame, err := WrapCell(c.Payload, c.CircuitID, uint8(c.C))
	if err != nil {
		return err
	}

	trace.Cell("send", w, c.CircuitID, c.C.String(), c.Payload)

	_, err = w.Write(frame)
	return err
}

func ReadFrame(r io.Reader) (Cell, error) {
	var header [CellHeaderSize]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return Cell{}, err
	}

	payloadLength := binary.BigEndian.Uint16(header[:LengthSize])
	frame := make([]byte, CellHeaderSize+int(payloadLength))
	copy(frame, header[:])

	if _, err := io.ReadFull(r, frame[CellHeaderSize:]); err != nil {
		return Cell{}, err
	}

	c := UnwrapCell(frame)
	trace.Cell("recv", r, c.CircuitID, c.C.String(), c.Payload)
	return *c, nil
}
