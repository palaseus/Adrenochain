package sync

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

type storedCursor struct {
	Version uint32 `json:"version"`
	Network string `json:"network"`
	Hash    string `json:"hash"`
	Height  uint64 `json:"height"`
}

// loadCursor reads a reconstructible resume hint. A missing file is empty.
// A corrupt file returns an error and is not treated as a chain tip.
func loadCursor(path string) (storedCursor, error) {
	if path == "" {
		return storedCursor{}, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return storedCursor{}, nil
		}
		return storedCursor{}, err
	}
	var cursor storedCursor
	if err := json.Unmarshal(raw, &cursor); err != nil {
		return storedCursor{}, err
	}
	if cursor.Version != 1 {
		return storedCursor{}, ErrMalformed
	}
	network, err := hex.DecodeString(cursor.Network)
	if err != nil || len(network) != 32 {
		return storedCursor{}, ErrMalformed
	}
	hash, err := hex.DecodeString(cursor.Hash)
	if err != nil || len(hash) != 32 {
		return storedCursor{}, ErrMalformed
	}
	return cursor, nil
}

func storeCursor(path string, cursor storedCursor) error {
	if path == "" {
		return nil
	}
	raw, err := json.Marshal(cursor)
	if err != nil {
		return err
	}
	return replaceCursor(path, func(file *os.File) error {
		_, err := file.Write(raw)
		return err
	}, os.Rename)
}

// replaceCursor owns the temporary-file and directory sync sequence.
func replaceCursor(path string, write func(*os.File) error, rename func(string, string) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".sync-progress-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err := write(file); err != nil {
		return err
	}
	if err := file.Sync(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	dir, err := os.Open(filepath.Dir(path))
	if err != nil {
		return err
	}
	defer dir.Close()
	if err := rename(file.Name(), path); err != nil {
		return err
	}
	return dir.Sync()
}

func cursorFromHistory(h History, path string) (*BlockPoint, error) {
	cursor, err := loadCursor(path)
	if err != nil || cursor.Version == 0 {
		return nil, err
	}
	network, err := h.Network()
	if err != nil {
		return nil, err
	}
	if hex.EncodeToString(network[:]) != cursor.Network {
		return nil, nil
	}
	raw, err := hex.DecodeString(cursor.Hash)
	if err != nil || len(raw) != 32 {
		return nil, ErrMalformed
	}
	var hash [32]byte
	copy(hash[:], raw)
	height, ok := h.Has(hash)
	if !ok {
		return nil, nil
	}
	return &BlockPoint{Height: height, Hash: hash}, nil
}

func rememberCursor(h History, path string, point BlockPoint) error {
	if _, ok := h.Has(point.Hash); !ok {
		return nil
	}
	network, err := h.Network()
	if err != nil {
		return err
	}
	return storeCursor(path, storedCursor{
		Version: 1,
		Network: hex.EncodeToString(network[:]),
		Hash:    hex.EncodeToString(point.Hash[:]),
		Height:  point.Height,
	})
}

// buildLocators samples the canonical chain and optionally offers a validated
// resume hash first. The resume hash may be on a side branch. The server
// ignores any locator that is not on its own canonical chain.
func buildLocators(h History, resume *BlockPoint, limit int) ([]BlockPoint, error) {
	if limit < 2 {
		limit = 2
	}
	tip, err := h.Tip()
	if err != nil {
		return nil, err
	}
	out := make([]BlockPoint, 0, limit)
	if resume != nil {
		if _, ok := h.Has(resume.Hash); ok {
			out = append(out, *resume)
		}
	}
	for _, height := range LocatorHeights(tip.Height, limit) {
		point, ok, err := h.HashAt(height)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		if len(out) > 0 && out[len(out)-1] == point {
			continue
		}
		out = append(out, point)
		if len(out) == limit {
			if point.Height != 0 {
				genesis, ok, err := h.HashAt(0)
				if err != nil {
					return nil, err
				}
				if ok {
					out[len(out)-1] = genesis
				}
			}
			break
		}
	}
	if len(out) == 0 {
		return nil, ErrNoAncestor
	}
	return out, nil
}
