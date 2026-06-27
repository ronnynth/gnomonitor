package gno

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gnomonitor/conf"
)

func TestCheckerPollOnceUpdatesMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/status":
			_, _ = w.Write([]byte(`{"result":{"node_info":{"network":"test-13","version":"v1.0.0-rc.0"},"sync_info":{"latest_block_height":"100","latest_block_time":"2026-06-27T04:15:39Z","catching_up":false},"validator_info":{"address":"g1status","voting_power":"0"}}}`))
		case "/net_info":
			_, _ = w.Write([]byte(`{"result":{"n_peers":"3"}}`))
		case "/validators":
			_, _ = w.Write([]byte(`{"result":{"block_height":"100","validators":[{"address":"g1status","voting_power":"10"}]}}`))
		case "/block":
			_, _ = w.Write([]byte(`{"result":{"block":{"header":{"chain_id":"test-13","height":"100","time":"2026-06-27T04:15:39Z","num_txs":"0","total_txs":"22","proposer_address":"g1status"},"data":{"txs":[]}}}}`))
		case "/commit":
			_, _ = w.Write([]byte(`{"result":{"signed_header":{"header":{"height":"100"},"commit":{"precommits":[{"validator_address":"g1status","timestamp":"2026-06-27T04:15:40Z"}]}}}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	checker := NewChecker(context.Background(), &conf.Gno{
		HostName:              "node",
		HttpURL:               server.URL,
		ChainName:             "gno",
		AutoDiscoverValidator: true,
		SigningWindow:         50,
	})

	if err := checker.PollOnce(context.Background()); err != nil {
		t.Fatalf("PollOnce returned error: %v", err)
	}
	if checker.ChainId != "test-13" {
		t.Fatalf("ChainId = %q, want test-13", checker.ChainId)
	}
	if checker.NodeVersion != "v1.0.0-rc.0" {
		t.Fatalf("NodeVersion = %q, want v1.0.0-rc.0", checker.NodeVersion)
	}
	if len(checker.validatorAddresses) != 1 || checker.validatorAddresses[0] != "g1status" {
		t.Fatalf("validatorAddresses = %#v, want [g1status]", checker.validatorAddresses)
	}
}
