package sync

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math/big"
)

const (
	pageWorkHintMax = 66
	pageFixedSize   = 1 + 32 + 2*40 + 1 + 1 + 2
	pageRecordSize  = 40 + 32 + 4
	frameRequest    = 1
	framePage       = 3
	frameIncomplete = 4

	syncVersion = 1

	reasonNetwork   = 1
	reasonAncestor  = 2
	reasonBudget    = 3
	reasonOversized = 4
	reasonMalformed = 5

	flagTipReached = 1
)

// ErrBudget means an operational limit stopped the exchange.
var ErrBudget = errors.New("sync resource budget exhausted")

// ErrNoAncestor means no offered locator is on the server's canonical chain.
var ErrNoAncestor = errors.New("no common canonical ancestor")

// ErrMalformed means the frame was rejected before it could change consensus.
var ErrMalformed = errors.New("malformed sync frame")

// ErrInvalidBlock means a locally validated prefix was kept and a later block failed.
var ErrInvalidBlock = errors.New("synced block failed local validation")

// ErrStalled means a deadline expired before a complete frame arrived.
var ErrStalled = errors.New("sync stream stalled")

// ErrIncomplete means the peer reported that it made no applicable progress.
var ErrIncomplete = errors.New("sync page incomplete")

// ErrBackoff means this peer is waiting after a failed attempt.
var ErrBackoff = errors.New("sync retry is waiting")

// BlockPoint is a height and block hash. Height is a hint. The hash is the identity.
type BlockPoint struct {
	Height uint64
	Hash   [32]byte
}

// PageBlock is one native block inside a contiguous canonical page.
type PageBlock struct {
	Point  BlockPoint
	Parent [32]byte
	Raw    []byte
}

// Page is a stable canonical span. AdvertisedWork is a scheduling hint.
// Adoption uses local validation and locally summed work.
type Page struct {
	Network        [32]byte
	Anchor         BlockPoint
	Snapshot       BlockPoint
	AdvertisedWork *big.Int
	TipReached     bool
	Blocks         []PageBlock
}

// Request asks for the canonical span after the first locator the server recognizes.
type Request struct {
	Network   [32]byte
	Locators  []BlockPoint
	Resume    [32]byte
	MaxBlocks int
	MaxBytes  int
}

// History is the local chain surface used by a page exchange.
// Accept must compare the native block hash with expect before changing state.
// A duplicate validated block returns already=true and a nil error.
// Remote work is not part of this surface.
type History interface {
	Network() ([32]byte, error)
	Tip() (BlockPoint, error)
	HashAt(height uint64) (BlockPoint, bool, error)
	// CanonicalSpan returns a stable contiguous span after anchor.
	// tip is the canonical tip of that snapshot, not a remote claim.
	CanonicalSpan(anchor BlockPoint, maxBlocks, maxBytes int) (tip BlockPoint, blocks []PageBlock, err error)
	Has(hash [32]byte) (height uint64, ok bool)
	Accept(raw []byte, expect [32]byte) (already bool, err error)
}

// LocatorHeights returns the canonical sample heights for a tip.
// The first samples are the ten most recent heights, then exponential steps, then genesis.
func LocatorHeights(tip uint64, limit int) []uint64 {
	if limit < 2 {
		limit = 2
	}
	stop := int64(tip) - 10
	if stop < -1 {
		stop = -1
	}
	heights := make([]uint64, 0, limit)
	for h := int64(tip); h > stop; h-- {
		heights = append(heights, uint64(h))
	}
	distance := uint64(16)
	for len(heights) < limit-1 && distance < tip && distance <= tip {
		heights = append(heights, tip-distance)
		if distance > tip/2 {
			break
		}
		distance *= 2
	}
	if len(heights) == 0 || heights[len(heights)-1] != 0 {
		if len(heights) < limit {
			heights = append(heights, 0)
		}
	}
	return heights
}

// ServePage selects a canonical ancestor and returns one bounded page.
// Advertised remote work is intentionally absent. A tall chain is not rejected
// for its height. The byte and block caps still apply.
func ServePage(h History, req Request, limits Limits) (Page, error) {
	local, err := h.Network()
	if err != nil {
		return Page{}, err
	}
	if local != req.Network {
		return Page{}, ErrIncompatibleNetwork
	}
	if len(req.Locators) < 1 || len(req.Locators) > limits.MaxLocators {
		return Page{}, ErrMalformed
	}
	tip, err := h.Tip()
	if err != nil {
		return Page{}, err
	}
	var anchor BlockPoint
	found := false
	for _, point := range req.Locators {
		if point.Height > tip.Height {
			continue
		}
		got, ok, err := h.HashAt(point.Height)
		if err != nil {
			return Page{}, err
		}
		if ok && got == point {
			anchor = point
			found = true
			break
		}
	}
	if !found {
		return Page{}, ErrNoAncestor
	}
	maxBlocks := req.MaxBlocks
	if maxBlocks < 1 || maxBlocks > limits.MaxPageBlocks {
		maxBlocks = limits.MaxPageBlocks
	}
	maxBytes := req.MaxBytes
	if maxBytes < 1 || maxBytes > limits.MaxPageBytes {
		maxBytes = limits.MaxPageBytes
	}
	// Reserve the optional work hint and one record before asking for a span.
	wireBytes := limits.MaxFrameBytes - pageFixedSize - pageWorkHintMax
	if wireBytes <= pageRecordSize {
		return Page{}, ErrIncomplete
	}
	if maxBytes > wireBytes-pageRecordSize {
		maxBytes = wireBytes - pageRecordSize
	}
	snap, blocks, err := h.CanonicalSpan(anchor, maxBlocks, maxBytes)
	if err != nil {
		return Page{}, err
	}
	page := Page{Network: local, Anchor: anchor, Snapshot: snap, Blocks: blocks}
	if len(page.Blocks) == 0 {
		if snap != anchor {
			return Page{}, fmt.Errorf("%w: no next block fits the negotiated page at height %d", ErrIncomplete, anchor.Height)
		}
		page.TipReached = true
		return page, nil
	}
	prev := anchor
	used, rawUsed := 0, 0
	for index, block := range page.Blocks {
		size := len(block.Raw)
		if size < 1 || size > limits.MaxFrameBytes || rawUsed > maxBytes-size {
			return Page{}, ErrIncomplete
		}
		if block.Parent != prev.Hash || block.Point.Height != prev.Height+1 || block.Point.Height > snap.Height {
			return Page{}, ErrIncomplete
		}
		if size > wireBytes-used-pageRecordSize {
			page.Blocks = page.Blocks[:index]
			break
		}
		rawUsed += size
		used += size + pageRecordSize
		prev = block.Point
	}
	page.TipReached = prev == snap
	return page, nil
}

// ApplyPage checks continuity before any Accept call, then validates in order.
// A later invalid block leaves the earlier accepted blocks in place.
// page.AdvertisedWork is ignored.
func ApplyPage(h History, offered []BlockPoint, page Page, limits Limits) (BlockPoint, error) {
	progress, _, err := applyPage(h, offered, page, limits)
	return progress, err
}

func applyPage(h History, offered []BlockPoint, page Page, limits Limits) (BlockPoint, bool, error) {
	local, err := h.Network()
	if err != nil {
		return BlockPoint{}, false, err
	}
	if local != page.Network {
		return BlockPoint{}, false, ErrIncompatibleNetwork
	}
	offeredOK := false
	for _, point := range offered {
		if point == page.Anchor {
			offeredOK = true
			break
		}
	}
	if !offeredOK {
		return BlockPoint{}, false, ErrMalformed
	}
	if height, ok := h.Has(page.Anchor.Hash); !ok || height != page.Anchor.Height {
		return BlockPoint{}, false, ErrNoAncestor
	}
	if len(page.Blocks) > limits.MaxPageBlocks {
		return BlockPoint{}, false, ErrMalformed
	}
	if len(page.Blocks) == 0 {
		if page.TipReached && page.Snapshot == page.Anchor {
			return page.Anchor, false, nil
		}
		return BlockPoint{}, false, ErrIncomplete
	}
	previous := page.Anchor
	used := 0
	for _, block := range page.Blocks {
		size := len(block.Raw)
		if size < 1 || size > limits.MaxFrameBytes || used > limits.MaxPageBytes-size {
			return BlockPoint{}, false, ErrMalformed
		}
		used += size
		if block.Parent != previous.Hash || block.Point.Height != previous.Height+1 || block.Point.Height > page.Snapshot.Height {
			return BlockPoint{}, false, ErrMalformed
		}
		previous = block.Point
	}
	if page.TipReached != (previous == page.Snapshot) || (previous.Height == page.Snapshot.Height && previous != page.Snapshot) {
		return BlockPoint{}, false, ErrMalformed
	}
	progress := page.Anchor
	changed := false
	for _, block := range page.Blocks {
		known, err := h.Accept(block.Raw, block.Point.Hash)
		if err != nil {
			return progress, changed, fmt.Errorf("%w: %v", ErrInvalidBlock, err)
		}
		progress = block.Point
		changed = changed || !known
	}
	return progress, changed, nil
}

func readPayload(r io.Reader, max int) ([]byte, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return nil, err
		}
		return nil, ErrStalled
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n == 0 || int(n) > max {
		return nil, ErrMalformed
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		if errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, io.EOF) {
			return nil, err
		}
		return nil, ErrStalled
	}
	return buf, nil
}

func writePayload(w io.Writer, payload []byte, max int) error {
	if len(payload) == 0 || len(payload) > max {
		return ErrMalformed
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(payload)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err := w.Write(payload)
	return err
}

// EncodeRequest serializes a versioned locator request, including its length prefix.
func EncodeRequest(req Request, maxFrame int) ([]byte, error) {
	if len(req.Locators) < 1 || len(req.Locators) > 255 {
		return nil, ErrMalformed
	}
	body := make([]byte, 0, 128+len(req.Locators)*40)
	body = append(body, frameRequest, syncVersion)
	body = append(body, req.Network[:]...)
	body = append(body, byte(len(req.Locators)))
	for _, point := range req.Locators {
		var height [8]byte
		binary.BigEndian.PutUint64(height[:], point.Height)
		body = append(body, height[:]...)
		body = append(body, point.Hash[:]...)
	}
	body = append(body, req.Resume[:]...)
	var tail [12]byte
	binary.BigEndian.PutUint64(tail[:8], uint64(req.MaxBlocks))
	binary.BigEndian.PutUint32(tail[8:], uint32(req.MaxBytes))
	body = append(body, tail[:]...)
	var hdr [4]byte
	if len(body) > maxFrame {
		return nil, ErrMalformed
	}
	binary.BigEndian.PutUint32(hdr[:], uint32(len(body)))
	return append(hdr[:], body...), nil
}

// DecodeRequest reads one request frame. It rejects an illegal length before allocating the body.
func DecodeRequest(r io.Reader, maxFrame int) (Request, error) {
	body, err := readPayload(r, maxFrame)
	if err != nil {
		return Request{}, err
	}
	return decodeRequestBody(body)
}

func decodeRequestBody(body []byte) (Request, error) {
	if len(body) < 2+32+1+32+12 || body[0] != frameRequest || body[1] != syncVersion {
		return Request{}, ErrMalformed
	}
	var req Request
	copy(req.Network[:], body[2:34])
	count := int(body[34])
	off := 35
	need := count*40 + 32 + 12
	if count < 1 || off+need != len(body) {
		return Request{}, ErrMalformed
	}
	req.Locators = make([]BlockPoint, count)
	for i := 0; i < count; i++ {
		req.Locators[i].Height = binary.BigEndian.Uint64(body[off : off+8])
		off += 8
		copy(req.Locators[i].Hash[:], body[off:off+32])
		off += 32
	}
	copy(req.Resume[:], body[off:off+32])
	off += 32
	req.MaxBlocks = int(binary.BigEndian.Uint64(body[off : off+8]))
	req.MaxBytes = int(binary.BigEndian.Uint32(body[off+8 : off+12]))
	return req, nil
}

// EncodePage serializes a page. The work hint is optional and is not consensus.
func EncodePage(page Page, maxFrame int) ([]byte, error) {
	body := make([]byte, 0, 256)
	body = append(body, framePage)
	body = append(body, page.Network[:]...)
	body = append(body, putPoint(page.Anchor)...)
	body = append(body, putPoint(page.Snapshot)...)
	work := []byte{}
	if page.AdvertisedWork != nil && page.AdvertisedWork.Sign() > 0 {
		work = page.AdvertisedWork.Bytes()
	}
	if len(work) > pageWorkHintMax {
		return nil, ErrMalformed
	}
	body = append(body, byte(len(work)))
	body = append(body, work...)
	flags := byte(0)
	if page.TipReached {
		flags = flagTipReached
	}
	body = append(body, flags)
	var count [2]byte
	if len(page.Blocks) > 65535 {
		return nil, ErrMalformed
	}
	binary.BigEndian.PutUint16(count[:], uint16(len(page.Blocks)))
	body = append(body, count[:]...)
	for _, block := range page.Blocks {
		if len(block.Raw) == 0 || len(block.Raw) > maxFrame-len(body)-pageRecordSize {
			return nil, ErrMalformed
		}
		body = append(body, putPoint(block.Point)...)
		body = append(body, block.Parent[:]...)
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(block.Raw)))
		body = append(body, n[:]...)
		body = append(body, block.Raw...)
	}
	if len(body) > maxFrame {
		return nil, ErrMalformed
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(body)))
	return append(hdr[:], body...), nil
}

// DecodePage reads one page frame.
func DecodePage(r io.Reader, maxFrame int) (Page, error) {
	body, err := readPayload(r, maxFrame)
	if err != nil {
		return Page{}, err
	}
	return decodePageBody(body, maxFrame, DefaultLimits().MaxPageBlocks)
}

func decodePageBody(body []byte, maxFrame, maxBlocks int) (Page, error) {
	// kind + network + anchor + snapshot + work len
	if len(body) < 1+32+40+40+1 || body[0] != framePage {
		return Page{}, ErrMalformed
	}
	var page Page
	off := 1
	copy(page.Network[:], body[off:off+32])
	off += 32
	var err error
	page.Anchor, off, err = takePoint(body, off)
	if err != nil {
		return Page{}, err
	}
	page.Snapshot, off, err = takePoint(body, off)
	if err != nil {
		return Page{}, err
	}
	workLen := int(body[off])
	off++
	if workLen > pageWorkHintMax || off+workLen+1+2 > len(body) {
		return Page{}, ErrMalformed
	}
	if workLen > 0 {
		page.AdvertisedWork = new(big.Int).SetBytes(body[off : off+workLen])
	}
	off += workLen
	if body[off] & ^byte(flagTipReached) != 0 {
		return Page{}, ErrMalformed
	}
	page.TipReached = body[off]&flagTipReached != 0
	off++
	count := int(binary.BigEndian.Uint16(body[off : off+2]))
	off += 2
	const minRecordBytes = pageRecordSize + 1
	if count > maxBlocks || count > (len(body)-off)/minRecordBytes {
		return Page{}, ErrMalformed
	}
	page.Blocks = make([]PageBlock, 0, count)
	used := 0
	for i := 0; i < count; i++ {
		var block PageBlock
		block.Point, off, err = takePoint(body, off)
		if err != nil {
			return Page{}, err
		}
		if off+32+4 > len(body) {
			return Page{}, ErrMalformed
		}
		copy(block.Parent[:], body[off:off+32])
		off += 32
		n := int(binary.BigEndian.Uint32(body[off : off+4]))
		off += 4
		if n < 1 || n > maxFrame || off+n > len(body) || used > maxFrame-n {
			return Page{}, ErrMalformed
		}
		block.Raw = append([]byte(nil), body[off:off+n]...)
		off += n
		used += n
		page.Blocks = append(page.Blocks, block)
	}
	if off != len(body) {
		return Page{}, ErrMalformed
	}
	return page, nil
}

func putPoint(point BlockPoint) []byte {
	buf := make([]byte, 40)
	binary.BigEndian.PutUint64(buf[:8], point.Height)
	copy(buf[8:], point.Hash[:])
	return buf
}

func takePoint(body []byte, off int) (BlockPoint, int, error) {
	if off+40 > len(body) {
		return BlockPoint{}, 0, ErrMalformed
	}
	var point BlockPoint
	point.Height = binary.BigEndian.Uint64(body[off : off+8])
	copy(point.Hash[:], body[off+8:off+40])
	return point, off + 40, nil
}

// EncodeIncomplete serializes an explicit non-consensus failure.
func EncodeIncomplete(reason byte, maxFrame int) ([]byte, error) {
	body := []byte{frameIncomplete, reason}
	if len(body) > maxFrame {
		return nil, ErrMalformed
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(body)))
	return append(hdr[:], body...), nil
}

// DecodeIncomplete reads an incomplete frame.
func DecodeIncomplete(body []byte) (byte, error) {
	if len(body) != 2 || body[0] != frameIncomplete {
		return 0, ErrMalformed
	}
	return body[1], nil
}

// ReadFrame returns the payload kind and body. Allocation happens only after the length check.
func ReadFrame(r io.Reader, maxFrame int) (byte, []byte, error) {
	body, err := readPayload(r, maxFrame)
	if err != nil {
		return 0, nil, err
	}
	return body[0], body, nil
}
