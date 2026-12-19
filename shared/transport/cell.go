package transport

import (
	"encoding/binary"
)

const (
	CircuitIDSize  = 2
	PortSize       = 2
	CellHeaderSize = CircuitIDSize + PortSize*2
)

type Cell struct {
	M         Message
	CircuitID uint16
	Src       uint16
	Dest      uint16
}

// m->wrapped msg
// src/dest -> port numbers for now
func WrapCell(m []byte, circuitID uint16, src uint16, dest uint16) []byte {
	buf := make([]byte, len(m)+CellHeaderSize)

	copy(buf, m)

	offset := len(m)

	binary.BigEndian.PutUint16(buf[offset:], circuitID)
	binary.BigEndian.PutUint16(buf[offset+2:], src)
	binary.BigEndian.PutUint16(buf[offset+4:], dest)

	return buf
}

func UnwrapCell(b []byte) *Cell {
	offset := len(b) - 6

	m := UnwrapMessage(b[:offset])

	circuitID := binary.BigEndian.Uint16(b[offset : offset+2])
	src := binary.BigEndian.Uint16(b[offset+2 : offset+4])
	dest := binary.BigEndian.Uint16(b[offset+4 : offset+6])

	return &Cell{
		M:         m,
		CircuitID: circuitID,
		Src:       src,
		Dest:      dest,
	}
}
