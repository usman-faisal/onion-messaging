package circuit

import (
	"net"
	keyexchange "usman-faisal/onion-messaging/internal/key-exchange"
)

type CircuitKey struct {
	Conn      net.Conn
	CircuitID uint16
}

type CircuitRoute struct {
	Next *CircuitKey

	Session *keyexchange.Session
}

type CircuitMap map[CircuitKey]*CircuitRoute

func NewCircuitMap() *CircuitMap {
	cm := make(CircuitMap)
	return &cm
}

func (cm *CircuitMap) Lookup(ck *CircuitKey) *CircuitRoute {
	return (*cm)[*ck]
}

func (cm *CircuitMap) Append(ck *CircuitKey, cr *CircuitRoute) {
	(*cm)[*ck] = cr
}
