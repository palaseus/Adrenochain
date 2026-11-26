package doccommit

import (
	"bytes"
	"crypto/sha256"
	"fmt"
)

const (
	proofDomain  = "ADRENOCHAIN_DOC_PROOF_V1"
	proofVersion = uint32(1)
	// MaxBundle is the largest accepted proof encoding.
	MaxBundle = 64 * 1024
	// MaxHeaders bounds the ancestor list carried beside the inclusion header.
	MaxHeaders = 32
	// MaxTxCanonical bounds the transaction preimage copied into a bundle.
	MaxTxCanonical = 48 * 1024

	flagBatch = 1 << 0
	flagChain = 1 << 1
	flagLink  = 1 << 2
)

// Header is the subset of a block header needed to rebuild its canonical
// preimage. Unix is the timestamp already reduced to seconds. This type does
// not check proof of work.
type Header struct {
	Version    uint32
	Prev       [32]byte
	Merkle     [32]byte
	Unix       uint64
	Difficulty uint64
	Nonce      uint64
	Height     uint64
}

// Bundle is a portable proof. Canonical chain membership is not a field.
// Salt, metadata, and the document stay outside the bundle.
type Bundle struct {
	Network    [32]byte
	Commitment [32]byte
	Batch      *Batch
	Chain      *ChainInclusion
	Ancestors  []Header
}

// Batch proves Commitment is at Index in a document set of Count leaves.
type Batch struct {
	Count uint32
	Index uint32
	Steps [][]byte
	Root  [32]byte
}

// ChainInclusion proves TxCanonical's SHA-256 is a transaction identifier
// in Header. The document commitment is bound only when that preimage
// contains a native data-carrier output equal to the bundle commitment.
// A transaction that merely appears in the block does not bind the document.
type ChainInclusion struct {
	TxIndex     uint32
	TxCount     uint32
	Steps       [][]byte
	TxCanonical []byte
	Header      Header
}

// HeaderBytes is the native block-header preimage.
// It matches block.Header.CanonicalBytes for a 32-byte previous hash and
// Merkle root: domain, version, length-prefixed hashes, Unix seconds,
// difficulty, nonce, height.
func HeaderBytes(h Header) []byte {
	var buf bytes.Buffer
	writeDomain(&buf, "ADRENOCHAIN_BLOCK_V1")
	writeU32(&buf, h.Version)
	writeBytes(&buf, h.Prev[:])
	writeBytes(&buf, h.Merkle[:])
	writeU64(&buf, h.Unix)
	writeU64(&buf, h.Difficulty)
	writeU64(&buf, h.Nonce)
	writeU64(&buf, h.Height)
	return buf.Bytes()
}

// HeaderHash is SHA-256 of HeaderBytes.
func HeaderHash(h Header) [32]byte {
	return sha256.Sum256(HeaderBytes(h))
}

// Marshal encodes a bundle. Trailing data is not produced. A batch or
// transaction path that does not verify against its own root is rejected,
// so this function does not emit a bundle the local verifier would fail.
func Marshal(b Bundle) ([]byte, error) {
	if b.Batch == nil && b.Chain == nil {
		return nil, fmt.Errorf("%w: empty proof", errProof)
	}
	if len(b.Ancestors) > 0 && b.Chain == nil {
		return nil, fmt.Errorf("%w: header link without a block", errProof)
	}
	if len(b.Ancestors) > MaxHeaders {
		return nil, fmt.Errorf("%w: too many headers", errProof)
	}
	if b.Batch != nil {
		if err := VerifyDocumentProof(b.Commitment[:], int(b.Batch.Index), int(b.Batch.Count), b.Batch.Steps, b.Batch.Root[:]); err != nil {
			return nil, err
		}
	}
	if b.Chain != nil {
		if len(b.Chain.TxCanonical) == 0 || len(b.Chain.TxCanonical) > MaxTxCanonical {
			return nil, fmt.Errorf("%w: transaction preimage length", errProof)
		}
		leaf := sha256.Sum256(b.Chain.TxCanonical)
		if err := VerifyTransactionProof(leaf[:], int(b.Chain.TxIndex), int(b.Chain.TxCount), b.Chain.Steps, b.Chain.Header.Merkle[:]); err != nil {
			return nil, err
		}
	}
	var buf bytes.Buffer
	writeDomain(&buf, proofDomain)
	writeU32(&buf, proofVersion)
	_, _ = buf.Write(b.Network[:])
	_, _ = buf.Write(b.Commitment[:])
	var flags byte
	if b.Batch != nil {
		flags |= flagBatch
	}
	if b.Chain != nil {
		flags |= flagChain
	}
	if len(b.Ancestors) > 0 {
		flags |= flagLink
	}
	_ = buf.WriteByte(flags)
	if b.Batch != nil {
		if err := writeBatch(&buf, b.Batch); err != nil {
			return nil, err
		}
	}
	if b.Chain != nil {
		if err := writeChain(&buf, b.Chain); err != nil {
			return nil, err
		}
	}
	if len(b.Ancestors) > 0 {
		var n [2]byte
		n[0] = byte(uint16(len(b.Ancestors)) >> 8)
		n[1] = byte(uint16(len(b.Ancestors)))
		_, _ = buf.Write(n[:])
		for _, h := range b.Ancestors {
			writeHeader(&buf, h)
		}
	}
	if buf.Len() > MaxBundle {
		return nil, fmt.Errorf("%w: bundle is %d bytes", errProof, buf.Len())
	}
	return buf.Bytes(), nil
}

func writeBatch(buf *bytes.Buffer, b *Batch) error {
	if len(b.Steps) > MaxSteps {
		return fmt.Errorf("%w: proof is too long", errProof)
	}
	writeU32(buf, b.Count)
	writeU32(buf, b.Index)
	var n [2]byte
	n[0] = byte(uint16(len(b.Steps)) >> 8)
	n[1] = byte(uint16(len(b.Steps)))
	_, _ = buf.Write(n[:])
	for _, step := range b.Steps {
		if len(step) != 32 {
			return fmt.Errorf("%w: sibling length", errProof)
		}
		_, _ = buf.Write(step)
	}
	_, _ = buf.Write(b.Root[:])
	return nil
}

func writeChain(buf *bytes.Buffer, c *ChainInclusion) error {
	if len(c.Steps) > MaxSteps {
		return fmt.Errorf("%w: proof is too long", errProof)
	}
	writeU32(buf, c.TxIndex)
	writeU32(buf, c.TxCount)
	var n [2]byte
	n[0] = byte(uint16(len(c.Steps)) >> 8)
	n[1] = byte(uint16(len(c.Steps)))
	_, _ = buf.Write(n[:])
	for _, step := range c.Steps {
		if len(step) != 32 {
			return fmt.Errorf("%w: sibling length", errProof)
		}
		_, _ = buf.Write(step)
	}
	if len(c.TxCanonical) > MaxTxCanonical {
		return fmt.Errorf("%w: transaction preimage length", errProof)
	}
	writeU32(buf, uint32(len(c.TxCanonical)))
	_, _ = buf.Write(c.TxCanonical)
	writeHeader(buf, c.Header)
	return nil
}

func writeHeader(buf *bytes.Buffer, h Header) {
	writeU32(buf, h.Version)
	_, _ = buf.Write(h.Prev[:])
	_, _ = buf.Write(h.Merkle[:])
	writeU64(buf, h.Unix)
	writeU64(buf, h.Difficulty)
	writeU64(buf, h.Nonce)
	writeU64(buf, h.Height)
}

// Parse decodes a bundle. The length is bounded before any section is
// allocated. Unknown flags, a header list without a block, a truncated
// buffer, and trailing bytes are rejected.
func Parse(raw []byte) (Bundle, error) {
	if len(raw) == 0 || len(raw) > MaxBundle {
		return Bundle{}, fmt.Errorf("%w: bundle length", errProof)
	}
	r := reader{b: raw}
	domainLen, err := r.u64()
	if err != nil || domainLen != uint64(len(proofDomain)) {
		return Bundle{}, fmt.Errorf("%w: domain", errProof)
	}
	domain, err := r.exact(len(proofDomain))
	if err != nil || string(domain) != proofDomain {
		return Bundle{}, fmt.Errorf("%w: domain", errProof)
	}
	version, err := r.u32()
	if err != nil || version != proofVersion {
		return Bundle{}, fmt.Errorf("%w: version", errProof)
	}
	var b Bundle
	b.Network, err = r.copy32()
	if err != nil {
		return Bundle{}, err
	}
	b.Commitment, err = r.copy32()
	if err != nil {
		return Bundle{}, err
	}
	flags, err := r.u8()
	if err != nil {
		return Bundle{}, err
	}
	if flags&^(flagBatch|flagChain|flagLink) != 0 {
		return Bundle{}, fmt.Errorf("%w: flags", errProof)
	}
	if flags&flagLink != 0 && flags&flagChain == 0 {
		return Bundle{}, fmt.Errorf("%w: header link without a block", errProof)
	}
	if flags&(flagBatch|flagChain) == 0 {
		return Bundle{}, fmt.Errorf("%w: empty proof", errProof)
	}
	if flags&flagBatch != 0 {
		batch, err := readBatch(&r)
		if err != nil {
			return Bundle{}, err
		}
		b.Batch = &batch
	}
	if flags&flagChain != 0 {
		inc, err := readChain(&r)
		if err != nil {
			return Bundle{}, err
		}
		b.Chain = &inc
	}
	if flags&flagLink != 0 {
		n, err := r.u16()
		if err != nil || n == 0 || int(n) > MaxHeaders {
			return Bundle{}, fmt.Errorf("%w: header link", errProof)
		}
		b.Ancestors = make([]Header, n)
		for i := 0; i < int(n); i++ {
			h, err := readHeader(&r)
			if err != nil {
				return Bundle{}, err
			}
			b.Ancestors[i] = h
		}
	}
	if err := r.done(); err != nil {
		return Bundle{}, fmt.Errorf("%w: trailing bytes", errProof)
	}
	return b, nil
}

func readBatch(r *reader) (Batch, error) {
	var b Batch
	var err error
	b.Count, err = r.u32()
	if err != nil {
		return Batch{}, err
	}
	b.Index, err = r.u32()
	if err != nil {
		return Batch{}, err
	}
	if b.Count == 0 || b.Count > MaxLeaves || b.Index >= b.Count {
		return Batch{}, fmt.Errorf("%w: leaf position", errProof)
	}
	n, err := r.u16()
	if err != nil || int(n) > MaxSteps {
		return Batch{}, fmt.Errorf("%w: proof is too long", errProof)
	}
	if n > 0 {
		b.Steps = make([][]byte, n)
	}
	for i := 0; i < int(n); i++ {
		step, err := r.exact(32)
		if err != nil {
			return Batch{}, err
		}
		b.Steps[i] = append([]byte(nil), step...)
	}
	b.Root, err = r.copy32()
	if err != nil {
		return Batch{}, err
	}
	return b, nil
}

func readChain(r *reader) (ChainInclusion, error) {
	var c ChainInclusion
	var err error
	c.TxIndex, err = r.u32()
	if err != nil {
		return ChainInclusion{}, err
	}
	c.TxCount, err = r.u32()
	if err != nil {
		return ChainInclusion{}, err
	}
	if c.TxCount == 0 || c.TxCount > MaxTxLeaves || c.TxIndex >= c.TxCount {
		return ChainInclusion{}, fmt.Errorf("%w: transaction index", errProof)
	}
	n, err := r.u16()
	if err != nil || int(n) > MaxSteps {
		return ChainInclusion{}, fmt.Errorf("%w: proof is too long", errProof)
	}
	if n > 0 {
		c.Steps = make([][]byte, n)
	}
	for i := 0; i < int(n); i++ {
		step, err := r.exact(32)
		if err != nil {
			return ChainInclusion{}, err
		}
		c.Steps[i] = append([]byte(nil), step...)
	}
	clen, err := r.u32()
	if err != nil || clen == 0 || clen > MaxTxCanonical {
		return ChainInclusion{}, fmt.Errorf("%w: transaction preimage length", errProof)
	}
	raw, err := r.exact(int(clen))
	if err != nil {
		return ChainInclusion{}, err
	}
	c.TxCanonical = append([]byte(nil), raw...)
	c.Header, err = readHeader(r)
	if err != nil {
		return ChainInclusion{}, err
	}
	return c, nil
}

func readHeader(r *reader) (Header, error) {
	var h Header
	var err error
	h.Version, err = r.u32()
	if err != nil {
		return Header{}, err
	}
	h.Prev, err = r.copy32()
	if err != nil {
		return Header{}, err
	}
	h.Merkle, err = r.copy32()
	if err != nil {
		return Header{}, err
	}
	h.Unix, err = r.u64()
	if err != nil {
		return Header{}, err
	}
	h.Difficulty, err = r.u64()
	if err != nil {
		return Header{}, err
	}
	h.Nonce, err = r.u64()
	if err != nil {
		return Header{}, err
	}
	h.Height, err = r.u64()
	if err != nil {
		return Header{}, err
	}
	return h, nil
}
