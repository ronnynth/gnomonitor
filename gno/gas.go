package gno

import (
	"encoding/base64"
	"strconv"

	_ "gnomonitor/gno/gnotx/bank"
	_ "gnomonitor/gno/gnotx/vm"

	"github.com/gnolang/gno/tm2/pkg/amino"
	_ "github.com/gnolang/gno/tm2/pkg/crypto/ed25519"
	_ "github.com/gnolang/gno/tm2/pkg/crypto/multisig"
	_ "github.com/gnolang/gno/tm2/pkg/crypto/secp256k1"
	"github.com/gnolang/gno/tm2/pkg/std"
)

type GasSummary struct {
	GasWanted int64
	GasUsed   int64
	Fees      map[string]int64
}

func SummarizeBlockResults(results *BlockResultsResponse) GasSummary {
	summary := GasSummary{Fees: map[string]int64{}}
	if results == nil {
		return summary
	}

	for _, tx := range results.Result.Results.DeliverTx {
		if wanted, err := strconv.ParseInt(tx.GasWanted, 10, 64); err == nil {
			summary.GasWanted += wanted
		}
		if used, err := strconv.ParseInt(tx.GasUsed, 10, 64); err == nil {
			summary.GasUsed += used
		}
	}

	return summary
}

func SummarizeGasFees(encodedTxs []string) map[string]int64 {
	fees := map[string]int64{}
	for _, encodedTx := range encodedTxs {
		raw, err := base64.StdEncoding.DecodeString(encodedTx)
		if err != nil {
			continue
		}

		var stdTx std.Tx
		if err := amino.Unmarshal(raw, &stdTx); err != nil {
			continue
		}

		denom := stdTx.Fee.GasFee.Denom
		if denom == "" {
			continue
		}
		fees[denom] += stdTx.Fee.GasFee.Amount
	}
	return fees
}
