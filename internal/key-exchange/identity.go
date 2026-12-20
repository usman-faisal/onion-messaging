package keyexchange

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/flynn/noise"
	"golang.org/x/crypto/curve25519"
)

const KeysDir = "keys"

func NewIdentity() (noise.DHKey, error) {
	return suite.GenerateKeypair(rand.Reader)
}

func LoadOrCreateIdentity(port int) (noise.DHKey, error) {
	path := filepath.Join(KeysDir, strconv.Itoa(port)+".key")
	priv, err := os.ReadFile(path)
	if err == nil {
		if len(priv) != 32 {
			return noise.DHKey{}, fmt.Errorf("identity file %s is %d bytes, expected 32", path, len(priv))
		}
		pub, err := curve25519.X25519(priv, curve25519.Basepoint)
		if err != nil {
			return noise.DHKey{}, fmt.Errorf("derive public key: %w", err)
		}
		return noise.DHKey{Private: priv, Public: pub}, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return noise.DHKey{}, fmt.Errorf("read identity: %w", err)
	}

	key, err := NewIdentity()
	if err != nil {
		return noise.DHKey{}, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return noise.DHKey{}, err
	}
	if err := os.WriteFile(path, key.Private, 0o600); err != nil {
		return noise.DHKey{}, fmt.Errorf("save identity: %w", err)
	}
	return key, nil
}
