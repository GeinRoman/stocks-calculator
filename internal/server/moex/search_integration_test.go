package moex

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Set MOEX_INTEGRATION=1 to run read-only requests against the live API.
func TestLiveStockAndBondSearch(t *testing.T) {
	if os.Getenv("MOEX_INTEGRATION") != "1" {
		t.Skip("set MOEX_INTEGRATION=1 to query MOEX")
	}
	client, err := New(4)
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	stocks := client.FindStocks(ctx, []string{"SBER"})
	require.Len(t, stocks, 1)
	require.NoError(t, stocks[0].Err)
	require.NotEmpty(t, stocks[0].SearchResults)
	found := false
	for _, result := range stocks[0].SearchResults {
		if result.Code == "SBER" && result.Err == nil {
			found = true
		}
	}
	require.True(t, found, "SBER quote was not available")
	bonds := client.FindBonds(ctx, []string{"SU26238RMFS4"})
	require.Len(t, bonds, 1)
	require.NoError(t, bonds[0].Err)
	require.NotEmpty(t, bonds[0].SearchResults)
	require.NoError(t, bonds[0].SearchResults[0].Err)
	require.Equal(t, "SU26238RMFS4", bonds[0].SearchResults[0].Code)
}
