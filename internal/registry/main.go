package registry

type Registry struct {
}

func NewRegistry() *Registry {
	return &Registry{}
}

// dummy function
func (r *Registry) BuildCircuit() []string {
	// returns a random list of nodes from the registry
	// right now only returns the port numbers
	return []string{
		"8002",
		"8003",
	}
}
