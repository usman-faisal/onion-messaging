package node

import (
	"usman-faisal/onion-messaging/internal/circuit"

	"github.com/flynn/noise"
)

type Node struct {
	identity noise.DHKey
	circuits *circuit.CircuitMap
}

func New(identity noise.DHKey) *Node {
	return &Node{identity: identity, circuits: circuit.NewCircuitMap()}
}
