//go:build go1.20

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/palaseus/adrenochain/pkg/nativev2"
	"github.com/palaseus/adrenochain/pkg/txv2"
	"github.com/stretchr/testify/require"
)

func TestV2DevKeyFileStaysPrivateAndIdentifiersDiffer(t *testing.T) {
	path := filepath.Join(t.TempDir(), "classical.json")
	pub, err := writeDevKey(path, "classical")
	require.NoError(t, err)
	info, err := os.Stat(path)
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Contains(t, string(raw), "secp_private_hex")
	printed, err := json.Marshal(pub)
	require.NoError(t, err)
	require.NotContains(t, string(printed), "secp_private_hex")

	var file devKeyFile
	require.NoError(t, json.Unmarshal(raw, &file))
	require.NotEmpty(t, file.SecpPrivate)
	require.NotContains(t, string(printed), file.SecpPrivate)

	network := bytes.Repeat([]byte{0x21}, 32)
	prev := bytes.Repeat([]byte{0x22}, 32)
	sec, prevOut, err := loadSpendKey(path, "", "", 1000)
	require.NoError(t, err)
	tx, intent, signed, err := signDevTx(network, prev, 0, prevOut, sec, 400, []txv2.Output{{
		Type: txv2.OutLegacy, Value: 600, Body: prevOut.Body,
	}})
	require.NoError(t, err)
	gotIntent, gotEnv, err := nativev2.Classify(network, tx)
	require.NoError(t, err)
	require.Equal(t, intent[:], gotIntent[:])
	require.Equal(t, gotEnv[:], tx.CalculateHash())
	require.NotEqual(t, intent[:], tx.CalculateHash())
	require.NotEqual(t, intent[:], signed[:])
	require.NotEqual(t, signed[:], tx.CalculateHash())
	require.Equal(t, prev, tx.Inputs[0].PrevTxHash)
}
