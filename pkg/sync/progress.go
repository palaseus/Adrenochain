package sync

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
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
	if height, ok := h.Has(point.Hash); !ok || height != point.Height {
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

// saveProgress can recover a cursor from a previously validated side-branch
// prefix. Canonical locators already cover known canonical progress.
func (s *Incremental) saveProgress(resume *BlockPoint, anchor, progress BlockPoint, changed bool) error {
	if s.path == "" || progress.Height <= anchor.Height {
		return nil
	}
	s.cursorMu.Lock()
	defer s.cursorMu.Unlock()
	if !changed {
		if resume != nil && *resume != anchor {
			// A canonical cursor is redundant. An unrelated side-branch
			// cursor still tracks a branch that might have more work.
			canonical, exists, err := s.hist.HashAt(resume.Height)
			if err != nil || !exists || canonical != *resume {
				return err
			}
		}
		canonical, exists, err := s.hist.HashAt(progress.Height)
		if err != nil || (exists && canonical == progress) {
			return err
		}
		current, _ := cursorFromHistory(s.hist, s.path)
		// A different completed pull may already have recorded useful progress.
		if (current == nil) != (resume == nil) || (resume != nil && *current != *resume) {
			return nil
		}
	}
	return rememberCursor(s.hist, s.path, progress)
}

// buildLocators offers a validated side-branch cursor first, then canonical
// samples from highest to lowest. A canonical cursor stays in height order.
func buildLocators(h History, resume *BlockPoint, limit int) ([]BlockPoint, error) {
	if limit < 2 {
		limit = 2
	}
	tip, err := h.Tip()
	if err != nil {
		return nil, err
	}
	out := make([]BlockPoint, 0, limit+1)
	canonicalStart := 0
	if resume != nil {
		if height, ok := h.Has(resume.Hash); ok && height == resume.Height {
			canonical, exists, err := h.HashAt(height)
			if err != nil {
				return nil, err
			}
			out = append(out, *resume)
			if !exists || canonical != *resume {
				canonicalStart = 1
			}
		} else {
			resume = nil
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
		if resume != nil && *resume == point {
			continue
		}
		out = append(out, point)
	}
	if len(out) == 0 {
		return nil, ErrNoAncestor
	}
	canonical := out[canonicalStart:]
	sort.SliceStable(canonical, func(i, j int) bool { return canonical[i].Height > canonical[j].Height })
	if len(out) > limit {
		if last := out[len(out)-1]; last.Height == 0 {
			out[limit-1] = last
		}
		out = out[:limit]
	}
	return out, nil
}
