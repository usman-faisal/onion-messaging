package registry

import (
	"fmt"
	"math/rand/v2"
)

const CircuitLength = 3

func BuildCircuit(selfPort, peerPort int) ([]Node, error) {
	reg, err := Load()
	if err != nil {
		return nil, err
	}

	candidates := make([]Node, 0, len(reg))
	for port, pub := range reg {
		if port == selfPort || port == peerPort {
			continue
		}
		candidates = append(candidates, Node{Port: port, StaticPub: pub})
	}

	if len(candidates) < CircuitLength {
		return nil, fmt.Errorf("need at least %d other nodes in the registry, found %d",
			CircuitLength, len(candidates))
	}

	rand.Shuffle(len(candidates), func(i, j int) {
		candidates[i], candidates[j] = candidates[j], candidates[i]
	})

	return candidates[:CircuitLength], nil
}
