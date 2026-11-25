package consensus

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestDefaultFactorTwoMultiEpoch(t *testing.T) {
	cfg := DefaultConsensusConfig()
	require.Equal(t, 2.0, cfg.DifficultyAdjustmentFactor)
	require.Equal(t, uint64(1), cfg.MinDifficulty)
	require.Equal(t, uint64(256), cfg.MaxDifficulty)
	require.Equal(t, uint64(2016), cfg.DifficultyAdjustmentInterval)
	require.Equal(t, 12*time.Second, cfg.TargetBlockTime)

	base, err := NetworkDigest(DevNetMonetaryPolicy(), cfg)
	require.NoError(t, err)
	faster := *cfg
	faster.DifficultyAdjustmentFactor = 4
	other, err := NetworkDigest(DevNetMonetaryPolicy(), &faster)
	require.NoError(t, err)
	require.NotEqual(t, base, other, "retarget factor is part of the network identity")

	type epoch struct {
		name   string
		actual time.Duration
		step   int64
	}
	expected := cfg.TargetBlockTime
	cases := []epoch{
		{"stable", expected, 0},
		{"twofold faster", expected / 2, 1},
		{"twofold slower", expected * 2, -1},
		{"tenfold faster", expected / 10, 1},
		{"tenfold slower", expected * 10, -1},
		{"just under twofold", expected - time.Second, 0},
		{"minimum clamp", expected * 1000, -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := RetargetDifficulty(8, tc.actual, expected, cfg.MinDifficulty, cfg.MaxDifficulty, cfg.DifficultyAdjustmentFactor)
			require.NoError(t, err)
			require.Equal(t, uint64(int64(8)+tc.step), got)
		})
	}

	// Alternating twofold changes oscillate by one exponent and do not run away.
	difficulty := uint64(8)
	for i := 0; i < 6; i++ {
		actual := expected / 2
		if i%2 == 1 {
			actual = expected * 2
		}
		difficulty, err = RetargetDifficulty(difficulty, actual, expected, cfg.MinDifficulty, cfg.MaxDifficulty, cfg.DifficultyAdjustmentFactor)
		require.NoError(t, err)
	}
	require.Equal(t, uint64(8), difficulty)

	// Ten successive twofold speedups move one step each, then stop at the maximum.
	difficulty = 250
	for i := 0; i < 20; i++ {
		difficulty, err = RetargetDifficulty(difficulty, expected/10, expected, cfg.MinDifficulty, cfg.MaxDifficulty, cfg.DifficultyAdjustmentFactor)
		require.NoError(t, err)
		require.LessOrEqual(t, difficulty, cfg.MaxDifficulty)
	}
	require.Equal(t, cfg.MaxDifficulty, difficulty)

	difficulty = 2
	for i := 0; i < 10; i++ {
		difficulty, err = RetargetDifficulty(difficulty, expected*10, expected, cfg.MinDifficulty, cfg.MaxDifficulty, cfg.DifficultyAdjustmentFactor)
		require.NoError(t, err)
		require.GreaterOrEqual(t, difficulty, cfg.MinDifficulty)
	}
	require.Equal(t, cfg.MinDifficulty, difficulty)
}
