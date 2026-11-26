package chain

import (
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/palaseus/adrenochain/pkg/consensus"
	"github.com/palaseus/adrenochain/pkg/storage"
	"github.com/stretchr/testify/require"
)

func TestStorageEngineRecoveryAndInventoryProtection(t *testing.T) {
	for _, engine := range []storage.StorageType{storage.StorageTypeFile, storage.StorageTypeLevelDB} {
		t.Run(string(engine), func(t *testing.T) {
			open := func(dir string) storage.StorageInterface {
				s, err := storage.NewStorageFactory().CreateStorage(engine, dir)
				require.NoError(t, err)
				return s
			}
			dir := t.TempDir()
			cfg := testConsensusConfig()
			s := open(dir)
			node, err := NewChain(DefaultChainConfig(), cfg, s)
			require.NoError(t, err)
			parent := node.GetBestBlock()
			for i := 0; i < 3; i++ {
				d, err := node.GetConsensus().ExpectedDifficulty(parent)
				require.NoError(t, err)
				b := minedBlock(parent, parent.Header.Height+1, d, parent.Header.Timestamp.Add(40*time.Second), "engine-recovery")
				require.NoError(t, node.AddBlock(b))
				parent = b
			}
			before, digest, err := node.DiagnosticView()
			require.NoError(t, err)
			require.NoError(t, s.Close())
			// Offline copies only. No live LevelDB directory is copied.
			backup := t.TempDir()
			copyDataFiles(t, dir, backup)
			s = open(dir)
			node, err = NewChain(DefaultChainConfig(), cfg, s)
			require.NoError(t, err)
			_, again, err := node.DiagnosticView()
			require.NoError(t, err)
			require.Equal(t, digest, again)
			require.NoError(t, s.Close())
			restore := t.TempDir()
			copyDataFiles(t, backup, restore)
			s = open(restore)
			restored, err := NewChain(DefaultChainConfig(), cfg, s)
			require.NoError(t, err)
			after, again, err := restored.DiagnosticView()
			require.NoError(t, err)
			require.Equal(t, digest, again)
			require.Equal(t, before.Outstanding, after.Outstanding)
			require.Equal(t, before.CoinbasePaid, after.CoinbasePaid)
			require.Equal(t, before.Tip, after.Tip)
			total, err := restored.TotalValue()
			require.NoError(t, err)
			require.Equal(t, after.Outstanding, total)
			require.NotNil(t, restored.GetBlockByHeight(1))
			require.NoError(t, s.Close())
			for _, fault := range []string{"wrong-network", "missing-metadata", "corrupt-tip", "corrupt-inventory-without-metadata"} {
				t.Run(fault, func(t *testing.T) {
					damaged := t.TempDir()
					copyDataFiles(t, backup, damaged)
					s := open(damaged)
					deleteState := func() {
						if engine == storage.StorageTypeFile {
							require.NoError(t, os.Remove(filepath.Join(damaged, "chainstate")))
						} else {
							require.NoError(t, s.Delete([]byte("chainstate")))
						}
					}
					corruptBlock := func(hash []byte) {
						if engine == storage.StorageTypeFile {
							require.NoError(t, os.WriteFile(filepath.Join(damaged, hex.EncodeToString(hash)), []byte("{"), 0600))
						} else {
							require.NoError(t, s.Write(append([]byte("block:"), hash...), []byte("{")))
						}
					}
					current := cfg
					switch fault {
					case "wrong-network":
						current = consensus.DefaultConsensusConfig()
					case "missing-metadata":
						deleteState()
					case "corrupt-tip":
						corruptBlock(before.Tip)
					case "corrupt-inventory-without-metadata":
						for h := uint64(0); h <= before.Height; h++ {
							corruptBlock(restored.GetBlockByHeight(h).CalculateHash())
						}
						deleteState()
					}
					countable := s.(interface{ CountBlockRecords() (int, error) })
					count, err := countable.CountBlockRecords()
					require.NoError(t, err)
					require.Equal(t, 4, count)
					_, err = NewChain(DefaultChainConfig(), current, s)
					require.Error(t, err)
					countAfter, err := countable.CountBlockRecords()
					require.NoError(t, err)
					require.Equal(t, count, countAfter, "failed recovery must preserve inventory")
					require.NoError(t, s.Close())
				})
			}
		})
	}
}
