package node

import (
	"github.com/flynn/noise"
)

type Node struct {
	identity noise.DHKey
}

func New(identity noise.DHKey) *Node {
	return &Node{identity: identity}
}
