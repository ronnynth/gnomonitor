package gno

import (
	"encoding/base64"
	"testing"

	txvm "gnomonitor/gno/gnotx/vm"

	"github.com/gnolang/gno/tm2/pkg/amino"
	"github.com/gnolang/gno/tm2/pkg/crypto"
	"github.com/gnolang/gno/tm2/pkg/std"
)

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

func TestSummarizeGasFeesDecodesVMCall(t *testing.T) {
	caller := crypto.AddressFromPreimage([]byte("caller"))
	tx := std.NewTx(
		[]std.Msg{txvm.MsgCall{Caller: caller, PkgPath: "gno.land/r/demo/test", Func: "Render"}},
		std.NewFee(1000, std.Coin{Denom: "ugnot", Amount: 42}),
		nil,
		"",
	)

	raw, err := amino.Marshal(tx)
	if err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}

	fees := SummarizeGasFees([]string{base64.StdEncoding.EncodeToString(raw)})
	if fees["ugnot"] != 42 {
		t.Fatalf("ugnot fee = %d, want 42", fees["ugnot"])
	}
}
