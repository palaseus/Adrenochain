package sync

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
)

// TxProtocolID is the direct transaction relay protocol. A sender pushes one
// JSON transaction. The receiver admits it through the mempool and does not
// announce it again. Gossip publication is separate and is not required for
// this path to succeed.
const TxProtocolID = "/adrenochain/tx/1.0.0"

const maxTxFrame = 1 << 20

// TxAdmit validates one raw transaction. A relay implementation must not
// publish the transaction again from this callback.
type TxAdmit func(raw []byte) error

// TxRelay delivers eligible transactions over a libp2p stream.
type TxRelay struct {
	host  host.Host
	admit TxAdmit
}

// NewTxRelay registers the stream handler. A nil host builds a relay that
// refuses to announce.
func NewTxRelay(h host.Host, admit TxAdmit) *TxRelay {
	relay := &TxRelay{host: h, admit: admit}
	if h != nil {
		h.SetStreamHandler(protocol.ID(TxProtocolID), relay.handle)
	}
	return relay
}

// Announce pushes raw to one connected peer. The peer's handler admits it
// and does not relay it onward.
func (t *TxRelay) Announce(ctx context.Context, id peer.ID, raw []byte) error {
	if t == nil || t.host == nil {
		return fmt.Errorf("transaction relay is not configured")
	}
	if len(raw) == 0 || len(raw) > maxTxFrame {
		return fmt.Errorf("transaction relay payload is invalid")
	}
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	stream, err := t.host.NewStream(network.WithNoDial(ctx, "transaction relay uses connected peers only"), id, protocol.ID(TxProtocolID))
	if err != nil {
		return fmt.Errorf("open transaction relay stream: %w", err)
	}
	defer stream.Close()
	deadline, _ := ctx.Deadline()
	_ = stream.SetDeadline(deadline)
	var hdr [4]byte
	binary.BigEndian.PutUint32(hdr[:], uint32(len(raw)))
	if _, err := stream.Write(hdr[:]); err != nil {
		return err
	}
	_, err = stream.Write(raw)
	return err
}

func (t *TxRelay) handle(stream network.Stream) {
	defer stream.Close()
	_ = stream.SetDeadline(time.Now().Add(5 * time.Second))
	if t == nil || t.admit == nil {
		return
	}
	var hdr [4]byte
	if _, err := io.ReadFull(stream, hdr[:]); err != nil {
		return
	}
	n := binary.BigEndian.Uint32(hdr[:])
	if n == 0 || n > maxTxFrame {
		return
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(stream, buf); err != nil {
		return
	}
	_ = t.admit(buf)
}
