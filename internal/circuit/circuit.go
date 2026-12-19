package circuit

import (
	"net"

	"github.com/flynn/noise"
)

type CircuitKey struct {
	Conn      net.Conn
	CircuitID uint16
}

type CircuitRoute struct {
	NextConn     net.Conn
	NextCiruitID uint16

	Send *noise.CipherState
	Recv *noise.CipherState
}

type CircuitMap map[CircuitKey]CircuitRoute

func (cm *CircuitMap) Lookup(ck *CircuitKey) CircuitRoute {
	return (*cm)[*ck]
}

func (cm *CircuitMap) Append(ck *CircuitKey, cr *CircuitRoute) {
	(*cm)[*ck] = *cr
}
