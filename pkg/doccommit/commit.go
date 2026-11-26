package doccommit

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	// Domain is the commitment domain. It is length-prefixed in the preimage.
	Domain = "ADRENOCHAIN_DOC_V1"
	// Version is the only commitment version this package writes or accepts.
	Version = uint32(1)
	// SaltSize is the only accepted non-empty salt length.
	SaltSize = 32
	// MaxDocument is the largest document a verifier will hash.
	// The length prefix itself is a uint64. Callers above this bound are rejected
	// before the body is read.
	MaxDocument = 32 << 20
	// MaxMetadata is the largest opaque metadata blob.
	MaxMetadata = 1024
)

var (
	errCommit = errors.New("doccommit: commitment rejected")
	errProof  = errors.New("doccommit: proof rejected")
)

// Commit hashes exact document bytes. salt is omitted when its length is 0.
// A present metadata blob may be empty. That is a different preimage from
// metadata that was not supplied. The document buffer is not modified.
func Commit(document, salt, metadata []byte, metadataPresent bool) ([32]byte, error) {
	if uint64(len(document)) > MaxDocument {
		return [32]byte{}, fmt.Errorf("%w: document is %d bytes", errCommit, len(document))
	}
	return commitTo(func(w io.Writer) error {
		if len(document) > 0 {
			_, err := w.Write(document)
			return err
		}
		return nil
	}, uint64(len(document)), salt, metadata, metadataPresent)
}

// CommitReader streams a document of known size. It reads exactly size bytes
// and no more. A short read is rejected.
func CommitReader(r io.Reader, size uint64, salt, metadata []byte, metadataPresent bool) ([32]byte, error) {
	if r == nil {
		return [32]byte{}, fmt.Errorf("%w: nil reader", errCommit)
	}
	if size > MaxDocument {
		return [32]byte{}, fmt.Errorf("%w: document is %d bytes", errCommit, size)
	}
	return commitTo(func(w io.Writer) error {
		n, err := io.Copy(w, io.LimitReader(r, int64(size)))
		if err != nil {
			return err
		}
		if uint64(n) != size {
			return fmt.Errorf("%w: short document", errCommit)
		}
		return nil
	}, size, salt, metadata, metadataPresent)
}

// HashFile streams a regular file. The file is opened read-only.
func HashFile(path string, salt, metadata []byte, metadataPresent bool) ([32]byte, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return [32]byte{}, 0, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return [32]byte{}, 0, err
	}
	if !info.Mode().IsRegular() {
		return [32]byte{}, 0, fmt.Errorf("%w: not a regular file", errCommit)
	}
	if info.Size() < 0 || uint64(info.Size()) > MaxDocument {
		return [32]byte{}, info.Size(), fmt.Errorf("%w: document is %d bytes", errCommit, info.Size())
	}
	sum, err := CommitReader(f, uint64(info.Size()), salt, metadata, metadataPresent)
	return sum, info.Size(), err
}

func commitTo(writeDoc func(io.Writer) error, size uint64, salt, metadata []byte, metadataPresent bool) ([32]byte, error) {
	if len(salt) != 0 && len(salt) != SaltSize {
		return [32]byte{}, fmt.Errorf("%w: salt must be empty or %d bytes", errCommit, SaltSize)
	}
	if metadataPresent {
		if len(metadata) > MaxMetadata {
			return [32]byte{}, fmt.Errorf("%w: metadata is %d bytes", errCommit, len(metadata))
		}
	} else if len(metadata) != 0 {
		return [32]byte{}, fmt.Errorf("%w: metadata bytes without the presence flag", errCommit)
	}
	h := sha256.New()
	writeDomain(h, Domain)
	writeU32(h, Version)
	writeBytes(h, salt)
	writeU64(h, size)
	if err := writeDoc(h); err != nil {
		return [32]byte{}, err
	}
	if metadataPresent {
		_, _ = h.Write([]byte{1})
		writeBytes(h, metadata)
	} else {
		_, _ = h.Write([]byte{0})
	}
	return sum(h), nil
}
