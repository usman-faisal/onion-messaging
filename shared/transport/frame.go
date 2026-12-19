package transport

import (
	"encoding/binary"
	"io"
)

func WriteFrame(w io.Writer, c *Cell) error {
	m, err := WrapMessage(c.M.Message, c.M.MessageType)
	if err != nil {
		return err
	}

	frame := WrapCell(m, c.CircuitID, c.Src, c.Dest)
	_, err = w.Write(frame)
	return err
}

func ReadFrame(r io.Reader) (Cell, error) {
	var header [headerLen]byte
	if _, err := io.ReadFull(r, header[:]); err != nil {
		return Cell{}, err
	}

	length := binary.BigEndian.Uint16(header[1:3])
	remaining := make([]byte, length+CellHeaderSize)
	if _, err := io.ReadFull(r, remaining); err != nil {
		return Cell{}, err
	}

	frame := make([]byte, headerLen+len(remaining))

	copy(frame, header[:])
	copy(frame[headerLen:], remaining)

	cell := UnwrapCell(frame)

	return *cell, nil
}
