package sync

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	"github.com/palaseus/adrenochain/pkg/block"
	"github.com/palaseus/adrenochain/pkg/chain"
)

// WorkProtocolID is the native block-sync protocol. A peer sends canonical
// blocks only when its cumulative work is strictly greater. Receiving blocks
// still goes through Chain.AddBlock.
const WorkProtocolID = "/adrenochain/work/1.0.0"

// ErrIncompatibleNetwork means the peer's consensus identity does not match.
// The connection can still exist. No block from that peer is applied.
var ErrIncompatibleNetwork = errors.New("peer network digest does not match")

const maxWorkFrame = 8 << 20
const maxWorkSyncHeight = 10000

type workStatus struct {
	Network string `json:"network"`
	Tip     string `json:"tip"`
	Height  uint64 `json:"height"`
	Work    string `json:"work"`
}

type workFrame struct {
	Kind   string          `json:"kind"`
	Status *workStatus     `json:"status,omitempty"`
	Block  json.RawMessage `json:"block,omitempty"`
}

// WorkSync serves and pulls canonical histories over an authenticated libp2p stream.
// Above maxWorkSyncHeight the legacy server sends status and then stops. That
// cap is not a consensus rule. Peers that speak IncrementalProtocolID continue
// with bounded pages and no height ceiling. A shared Limiter, when set, applies
// the same byte and stream budgets to this older protocol.
type WorkSync struct {
	host  host.Host
	chain *chain.Chain
	lim   *Limiter
}

// SetLimiter attaches the process-wide sync budget. A nil limiter preserves
// the historical per-frame behavior used by existing callers.
func (w *WorkSync) SetLimiter(lim *Limiter) {
	if w != nil {
		w.lim = lim
	}
}

// NewWorkSync registers the stream handler on host.
func NewWorkSync(h host.Host, node *chain.Chain) *WorkSync {
	ws := &WorkSync{host: h, chain: node}
	if h != nil {
		h.SetStreamHandler(protocol.ID(WorkProtocolID), ws.handle)
	}
	return ws
}

// Pull asks a connected peer for its status and applies canonical blocks the
// peer sends. It does not dial. The server sends blocks only when its work is
// strictly greater. The client still applies block frames it receives.
func (w *WorkSync) Pull(ctx context.Context, id peer.ID) error {
	if w == nil || w.host == nil || w.chain == nil {
		return fmt.Errorf("work sync is not configured")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	// Pull runs on peers that are already connected. NewStream would dial
	// again, which reconnects a peer an operator just disconnected.
	ctx = network.WithNoDial(ctx, "work sync does not dial")
	if err := w.acquire(id); err != nil {
		return err
	}
	defer w.release(id)
	stream, err := w.host.NewStream(ctx, id, protocol.ID(WorkProtocolID))
	if err != nil {
		return fmt.Errorf("open work sync stream: %w", err)
	}
	defer stream.Close()
	_ = stream.SetReadDeadline(time.Now().Add(10 * time.Second))
	_ = stream.SetWriteDeadline(time.Now().Add(20 * time.Second))
	local, err := w.localStatus()
	if err != nil {
		return err
	}
	if err := writeFrame(stream, workFrame{Kind: "status", Status: &local}, w.charger(id)); err != nil {
		return err
	}
	var blocks int
	for {
		_ = stream.SetReadDeadline(time.Now().Add(10 * time.Second))
		frame, err := readFrame(stream, w.charger(id))
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch frame.Kind {
		case "status":
			if frame.Status == nil {
				return fmt.Errorf("work sync status is missing")
			}
			if frame.Status.Network != local.Network {
				return ErrIncompatibleNetwork
			}
		case "block":
			blocks++
			if blocks > maxWorkSyncHeight {
				return fmt.Errorf("work sync exceeded %d blocks", maxWorkSyncHeight)
			}
			var decoded block.Block
			if err := json.Unmarshal(frame.Block, &decoded); err != nil {
				return fmt.Errorf("decode synced block: %w", err)
			}
			if err := w.chain.AddBlock(&decoded); err != nil {
				if !benignSyncAdd(err) {
					return fmt.Errorf("add synced block: %w", err)
				}
			}
		default:
			return fmt.Errorf("unknown work sync frame %q", frame.Kind)
		}
	}
	return nil
}

func (w *WorkSync) handle(stream network.Stream) {
	defer stream.Close()
	if w == nil || w.chain == nil {
		return
	}
	remote := stream.Conn().RemotePeer()
	if err := w.acquire(remote); err != nil {
		return
	}
	defer w.release(remote)
	_ = stream.SetReadDeadline(time.Now().Add(10 * time.Second))
	request, err := readFrame(stream, w.charger(remote))
	if err != nil || request.Status == nil {
		return
	}
	local, err := w.localStatus()
	if err != nil {
		return
	}
	_ = stream.SetWriteDeadline(time.Now().Add(20 * time.Second))
	if err := writeFrame(stream, workFrame{Kind: "status", Status: &local}, w.charger(remote)); err != nil {
		return
	}
	if request.Status.Network != local.Network {
		return
	}
	remoteWork, ok := new(big.Int).SetString(request.Status.Work, 10)
	if !ok {
		return
	}
	localWork, ok := new(big.Int).SetString(local.Work, 10)
	if !ok || localWork.Cmp(remoteWork) <= 0 {
		return
	}
	if local.Height > maxWorkSyncHeight {
		return
	}
	for height := uint64(1); height <= local.Height; height++ {
		current := w.chain.GetBlockByHeight(height)
		if current == nil {
			return
		}
		raw, err := json.Marshal(current)
		if err != nil {
			return
		}
		if err := writeFrame(stream, workFrame{Kind: "block", Block: raw}, w.charger(remote)); err != nil {
			return
		}
	}
}

func (w *WorkSync) charger(id peer.ID) func(int) error {
	return func(n int) error {
		if w == nil || w.lim == nil {
			return nil
		}
		return w.lim.Charge(id.String(), n)
	}
}

func (w *WorkSync) acquire(id peer.ID) error {
	if w == nil || w.lim == nil {
		return nil
	}
	return w.lim.Acquire(id.String())
}

func (w *WorkSync) release(id peer.ID) {
	if w == nil || w.lim == nil {
		return
	}
	w.lim.Release(id.String())
}

func (w *WorkSync) localStatus() (workStatus, error) {
	view, _, err := w.chain.DiagnosticView()
	if err != nil {
		return workStatus{}, err
	}
	work := "0"
	if view.Work != nil {
		work = view.Work.Text(10)
	}
	return workStatus{
		Network: hex.EncodeToString(view.NetworkID),
		Tip:     hex.EncodeToString(view.Tip),
		Height:  view.Height,
		Work:    work,
	}, nil
}

func benignSyncAdd(err error) bool {
	if err == nil {
		return true
	}
	text := err.Error()
	return text == "block already exists" || text == "genesis block is created with the chain"
}

func writeFrame(w io.Writer, frame workFrame, charge func(int) error) error {
	payload, err := json.Marshal(frame)
	if err != nil {
		return err
	}
	if len(payload) == 0 || len(payload) > maxWorkFrame {
		return fmt.Errorf("work sync frame is too large")
	}
	if charge != nil {
		if err := charge(len(payload) + 4); err != nil {
			return err
		}
	}
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(payload)))
	if _, err := w.Write(hdr[:]); err != nil {
		return err
	}
	_, err = w.Write(payload)
	return err
}

func readFrame(r io.Reader, charge func(int) error) (workFrame, error) {
	var hdr [4]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return workFrame{}, err
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n == 0 || n > maxWorkFrame {
		return workFrame{}, fmt.Errorf("work sync frame is too large")
	}
	if charge != nil {
		if err := charge(int(n) + 4); err != nil {
			return workFrame{}, err
		}
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(r, buf); err != nil {
		return workFrame{}, err
	}
	var frame workFrame
	if err := json.Unmarshal(buf, &frame); err != nil {
		return workFrame{}, err
	}
	return frame, nil
}
