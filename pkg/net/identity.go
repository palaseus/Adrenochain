package net

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"

	"github.com/libp2p/go-libp2p/core/crypto"
)

// identityFromConfig returns the libp2p key for this process.
// An empty path generates an ephemeral key and is what tests use.
// A path loads the existing key or creates one with O_EXCL. A corrupt file
// is an error. The key is not regenerated, because that would silently
// change the peer identity. Copying the file copies the identity.
func identityFromConfig(path string) (crypto.PrivKey, error) {
	if path == "" {
		priv, _, err := crypto.GenerateKeyPairWithReader(crypto.Ed25519, 2048, rand.Reader)
		if err != nil {
			return nil, fmt.Errorf("generate peer identity: %w", err)
		}
		return priv, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("peer identity directory: %w", err)
	}
	raw, err := os.ReadFile(path)
	if err == nil {
		priv, unmarshalErr := crypto.UnmarshalPrivateKey(raw)
		if unmarshalErr != nil {
			return nil, fmt.Errorf("peer identity %s is corrupt and was not regenerated: %w", path, unmarshalErr)
		}
		return priv, nil
	}
	if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read peer identity: %w", err)
	}
	priv, _, err := crypto.GenerateKeyPairWithReader(crypto.Ed25519, 2048, rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generate peer identity: %w", err)
	}
	encoded, err := crypto.MarshalPrivateKey(priv)
	if err != nil {
		return nil, fmt.Errorf("encode peer identity: %w", err)
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		if os.IsExist(err) {
			return identityFromConfig(path)
		}
		return nil, fmt.Errorf("create peer identity: %w", err)
	}
	_, writeErr := file.Write(encoded)
	closeErr := file.Close()
	if writeErr != nil {
		return nil, fmt.Errorf("write peer identity: %w", writeErr)
	}
	if closeErr != nil {
		return nil, fmt.Errorf("write peer identity: %w", closeErr)
	}
	return priv, nil
}
