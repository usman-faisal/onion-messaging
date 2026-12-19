package transport

import (
	"encoding/binary"
)

const (
	CircuitIDSize  = 2
	CellHeaderSize = CircuitIDSize
)

type Cell struct {
	M         Message
	CircuitID uint16
}

// m->wrapped msg
// src/dest -> port numbers for now
func WrapCell(m []byte, circuitID uint16) []byte {
	buf := make([]byte, len(m)+CellHeaderSize)

	copy(buf, m)

	offset := len(m)

	binary.BigEndian.PutUint16(buf[offset:], circuitID)

	return buf
}

func UnwrapCell(b []byte) *Cell {
	offset := len(b) - CellHeaderSize

	m := UnwrapMessage(b[:offset])

	circuitID := binary.BigEndian.Uint16(b[offset : offset+2])

	return &Cell{
		M:         m,
		CircuitID: circuitID,
	}
}
