package gno

import "testing"

func TestSummarizeBlockResults(t *testing.T) {
	results := &BlockResultsResponse{
		Result: BlockResultsResult{
			Results: DeliverTxResults{
				DeliverTx: []DeliverTx{
					{GasWanted: "10", GasUsed: "7"},
					{GasWanted: "5", GasUsed: "4"},
				},
			},
		},
	}

	got := SummarizeBlockResults(results)
	if got.GasWanted != 15 {
		t.Fatalf("GasWanted = %d, want 15", got.GasWanted)
	}
	if got.GasUsed != 11 {
		t.Fatalf("GasUsed = %d, want 11", got.GasUsed)
	}
}

func TestSummarizeBlockResultsIgnoresBadNumbers(t *testing.T) {
	results := &BlockResultsResponse{
		Result: BlockResultsResult{
			Results: DeliverTxResults{
				DeliverTx: []DeliverTx{
					{GasWanted: "bad", GasUsed: "3"},
				},
			},
		},
	}

	got := SummarizeBlockResults(results)
	if got.GasWanted != 0 {
		t.Fatalf("GasWanted = %d, want 0", got.GasWanted)
	}
	if got.GasUsed != 3 {
		t.Fatalf("GasUsed = %d, want 3", got.GasUsed)
	}
}
