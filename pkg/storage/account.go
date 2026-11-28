package storage

import (
	"os"
	"path/filepath"
)

func (s *Storage) reconstructAccount() error {
	if s == nil {
		return os.ErrInvalid
	}
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	return s.reconstructAccountLocked()
}

func (s *Storage) reconstructAccountLocked() error {
	if s.accountValid {
		return nil
	}
	entries, err := os.ReadDir(s.dataDir)
	s.accountScans++
	if err != nil {
		s.accountValid = false
		return err
	}
	files := make(map[string]int64, len(entries))
	var total int64
	for _, entry := range entries {
		name := entry.Name()
		if name == ".storage-owner" {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			s.accountValid = false
			return err
		}
		files[name] = info.Size()
		total += info.Size()
	}
	s.accountFiles = files
	s.accountTotal = total
	s.accountValid = true
	return nil
}

func (s *Storage) invalidateAccount() {
	if s == nil {
		return
	}
	s.accountMu.Lock()
	s.accountValid = false
	s.accountMu.Unlock()
}

func (s *Storage) noteReplacement(name string, size int64) {
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	if !s.accountValid {
		return
	}
	old := s.accountFiles[name]
	s.accountTotal = s.accountTotal - old + size
	s.accountFiles[name] = size
}

// AccountScans reports how many times the directory was read for quota.
// A valid cache keeps this at the open scan.
func (s *Storage) AccountScans() int {
	if s == nil {
		return 0
	}
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	return s.accountScans
}

func (s *Storage) removeAccounted(name string) error {
	s.mutationMu.Lock()
	defer s.mutationMu.Unlock()
	if s.owner == nil {
		return os.ErrClosed
	}
	if err := os.Remove(filepath.Join(s.dataDir, name)); err != nil {
		s.invalidateAccount()
		return err
	}
	s.accountMu.Lock()
	defer s.accountMu.Unlock()
	if s.accountValid {
		s.accountTotal -= s.accountFiles[name]
		delete(s.accountFiles, name)
	}
	return nil
}
