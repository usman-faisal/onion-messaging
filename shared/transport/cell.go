package transport

import (
	"encoding/binary"
	"fmt"
)

const (
	LengthSize     = 2
	CircuitIDSize  = 2
	CommandSize    = 1
	CellHeaderSize = CircuitIDSize + LengthSize + CommandSize
	MaxPayloadLen  = 65535
)

type Cell struct {
	Length    uint16
	CircuitID uint16
	C         Command
	Payload   []byte
}

// m->wrapped msg
// src/dest -> port numbers for now
func WrapCell(m []byte, circuitID uint16, command uint8) ([]byte, error) {
	if len(m) > MaxPayloadLen {
		return nil, fmt.Errorf("cell payload is %d bytes, max is %d", len(m), MaxPayloadLen)
	}

	buf := make([]byte, CellHeaderSize+len(m))

	offset := 0

	binary.BigEndian.PutUint16(buf[offset:], uint16(len(m)))

	offset += LengthSize
	binary.BigEndian.PutUint16(buf[offset:], circuitID)

	offset += CircuitIDSize
	buf[offset] = command

	offset += CommandSize
	copy(buf[offset:], m)

	return buf, nil
}

func UnwrapCell(b []byte) *Cell {
	offset := 0

	length := binary.BigEndian.Uint16(b[offset : offset+2])

	offset += LengthSize
	circuitID := binary.BigEndian.Uint16(b[offset : offset+2])

	offset += CircuitIDSize
	command := Command(b[offset])

	offset += CommandSize

	return &Cell{
		Length:    length,
		CircuitID: circuitID,
		C:         command,
		Payload:   b[offset : offset+int(length)],
	}
}
