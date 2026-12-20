package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"strconv"
	"sync"
)

const FilePath = "registry.json"

type Registry map[int][]byte

type Node struct {
	Port      int
	StaticPub []byte
}

var mu sync.Mutex

func Addr(port int) string {
	return net.JoinHostPort("localhost", strconv.Itoa(port))
}

func Load() (Registry, error) {
	reg := Registry{}

	data, err := os.ReadFile(FilePath)
	if errors.Is(err, os.ErrNotExist) {
		return reg, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read registry: %w", err)
	}
	if len(data) == 0 {
		return reg, nil
	}

	if err := json.Unmarshal(data, &reg); err != nil {
		return nil, fmt.Errorf("parse registry: %w", err)
	}
	return reg, nil
}

func (r Registry) Save() error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return fmt.Errorf("encode registry: %w", err)
	}

	tmp := FilePath + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return fmt.Errorf("write registry: %w", err)
	}
	if err := os.Rename(tmp, FilePath); err != nil {
		return fmt.Errorf("replace registry: %w", err)
	}
	return nil
}

func Register(port int, pub []byte) error {
	mu.Lock()
	defer mu.Unlock()

	reg, err := Load()
	if err != nil {
		return err
	}
	reg[port] = pub
	return reg.Save()
}

func Unregister(port int) error {
	mu.Lock()
	defer mu.Unlock()

	reg, err := Load()
	if err != nil {
		return err
	}
	delete(reg, port)
	return reg.Save()
}

func Lookup(port int) ([]byte, bool, error) {
	reg, err := Load()
	if err != nil {
		return nil, false, err
	}
	pub, ok := reg[port]
	return pub, ok, nil
}
