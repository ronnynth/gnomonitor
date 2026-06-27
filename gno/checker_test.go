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
			if got := r.URL.Query().Get("height"); got != "100" {
				t.Fatalf("validators height query = %q, want 100", got)
			}
			_, _ = w.Write([]byte(`{"result":{"block_height":"100","validators":[{"address":"g1status","voting_power":"10"}]}}`))
		case "/block":
			_, _ = w.Write([]byte(`{"result":{"block":{"header":{"chain_id":"test-13","height":"100","time":"2026-06-27T04:15:39Z","num_txs":"0","total_txs":"22","proposer_address":"g1status"},"data":{"txs":[]}}}}`))
		case "/commit":
			if got := r.URL.Query().Get("height"); got != "100" {
				t.Fatalf("commit height query = %q, want 100", got)
			}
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

func TestCheckerPollOnceContinuesWhenStatusFails(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/status":
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"status down"}`))
		case "/net_info":
			_, _ = w.Write([]byte(`{"result":{"n_peers":"3"}}`))
		case "/validators":
			if got := r.URL.Query().Get("height"); got != "100" {
				t.Fatalf("validators height query = %q, want 100", got)
			}
			_, _ = w.Write([]byte(`{"result":{"block_height":"100","validators":[{"address":"g1status","voting_power":"10"}]}}`))
		case "/block":
			_, _ = w.Write([]byte(`{"result":{"block":{"header":{"chain_id":"test-13","height":"100","time":"2026-06-27T04:15:39Z","num_txs":"0","total_txs":"22","proposer_address":"g1status"},"data":{"txs":[]}}}}`))
		case "/commit":
			if got := r.URL.Query().Get("height"); got != "100" {
				t.Fatalf("commit height query = %q, want 100", got)
			}
			_, _ = w.Write([]byte(`{"result":{"signed_header":{"header":{"height":"100"},"commit":{"precommits":[{"validator_address":"g1status","timestamp":"2026-06-27T04:15:40Z"}]}}}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	checker := NewChecker(context.Background(), &conf.Gno{
		HostName:           "node",
		HttpURL:            server.URL,
		ChainName:          "gno",
		SigningWindow:      50,
		ValidatorAddresses: []string{"g1status"},
	})

	if err := checker.PollOnce(context.Background()); err == nil {
		t.Fatal("PollOnce returned nil error, want status error after partial collection")
	}
	if checker.lastHeight != 100 {
		t.Fatalf("lastHeight = %d, want 100", checker.lastHeight)
	}

	counts := checker.windows["g1status"].Counts()
	if counts[StatusProposed] != 1 {
		t.Fatalf("proposed count = %d, want 1", counts[StatusProposed])
	}
}

func TestCheckerPollOnceSkipsSigningWhenCommitHeightMismatches(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/status":
			_, _ = w.Write([]byte(`{"result":{"node_info":{"network":"test-13","version":"v1.0.0-rc.0"},"sync_info":{"latest_block_height":"100","latest_block_time":"2026-06-27T04:15:39Z","catching_up":false},"validator_info":{"address":"g1status","voting_power":"10"}}}`))
		case "/net_info":
			_, _ = w.Write([]byte(`{"result":{"n_peers":"3"}}`))
		case "/block":
			_, _ = w.Write([]byte(`{"result":{"block":{"header":{"chain_id":"test-13","height":"100","time":"2026-06-27T04:15:39Z","num_txs":"0","total_txs":"22","proposer_address":"g1status"},"data":{"txs":[]}}}}`))
		case "/validators":
			if got := r.URL.Query().Get("height"); got != "100" {
				t.Fatalf("validators height query = %q, want 100", got)
			}
			_, _ = w.Write([]byte(`{"result":{"block_height":"100","validators":[{"address":"g1status","voting_power":"10"}]}}`))
		case "/commit":
			if got := r.URL.Query().Get("height"); got != "100" {
				t.Fatalf("commit height query = %q, want 100", got)
			}
			_, _ = w.Write([]byte(`{"result":{"signed_header":{"header":{"height":"101"},"commit":{"precommits":[{"validator_address":"g1status","timestamp":"2026-06-27T04:15:40Z"}]}}}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	checker := NewChecker(context.Background(), &conf.Gno{
		HostName:           "node",
		HttpURL:            server.URL,
		ChainName:          "gno",
		SigningWindow:      50,
		ValidatorAddresses: []string{"g1status"},
	})

	if err := checker.PollOnce(context.Background()); err == nil {
		t.Fatal("PollOnce returned nil error, want commit height mismatch")
	}
	if checker.lastHeight != 0 {
		t.Fatalf("lastHeight = %d, want 0", checker.lastHeight)
	}
	counts := checker.windows["g1status"].Counts()
	if counts[StatusSigned] != 0 || counts[StatusProposed] != 0 || counts[StatusMissed] != 0 {
		t.Fatalf("signing window advanced on mismatched commit height: %#v", counts)
	}
}

func TestCheckerPollOnceDoesNotFailWhenBlockResultsUnavailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/status":
			_, _ = w.Write([]byte(`{"result":{"node_info":{"network":"test-13","version":"v1.0.0-rc.0"},"sync_info":{"latest_block_height":"100","latest_block_time":"2026-06-27T04:15:39Z","catching_up":false},"validator_info":{"address":"g1status","voting_power":"10"}}}`))
		case "/net_info":
			_, _ = w.Write([]byte(`{"result":{"n_peers":"3"}}`))
		case "/block":
			_, _ = w.Write([]byte(`{"result":{"block":{"header":{"chain_id":"test-13","height":"100","time":"2026-06-27T04:15:39Z","num_txs":"1","total_txs":"22","proposer_address":"g1status"},"data":{"txs":["not-a-valid-tx"]}}}}`))
		case "/validators":
			_, _ = w.Write([]byte(`{"result":{"block_height":"100","validators":[{"address":"g1status","voting_power":"10"}]}}`))
		case "/commit":
			_, _ = w.Write([]byte(`{"result":{"signed_header":{"header":{"height":"100"},"commit":{"precommits":[{"validator_address":"g1status","timestamp":"2026-06-27T04:15:40Z"}]}}}}`))
		case "/block_results":
			if got := r.URL.Query().Get("height"); got != "100" {
				t.Fatalf("block_results height query = %q, want 100", got)
			}
			_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","error":{"code":-32603,"message":"Internal error","data":"Could not find results for height #100"}}`))
		default:
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
	}))
	defer server.Close()

	checker := NewChecker(context.Background(), &conf.Gno{
		HostName:           "node",
		HttpURL:            server.URL,
		ChainName:          "gno",
		SigningWindow:      50,
		ValidatorAddresses: []string{"g1status"},
	})

	if err := checker.PollOnce(context.Background()); err != nil {
		t.Fatalf("PollOnce returned error: %v", err)
	}
}

func TestCheckerRecordGasFeesClearsMissingDenoms(t *testing.T) {
	checker := NewChecker(context.Background(), &conf.Gno{
		HostName:  "node",
		HttpURL:   "http://127.0.0.1:26657",
		ChainName: "gno",
	})

	checker.recordGasFees(map[string]int64{"ugnot": 10})
	if _, ok := checker.gasFeeDenoms["ugnot"]; !ok {
		t.Fatal("ugnot denom was not tracked")
	}

	checker.recordGasFees(map[string]int64{})
	if _, ok := checker.gasFeeDenoms["ugnot"]; !ok {
		t.Fatal("ugnot denom should remain tracked so later empty blocks can clear the gauge")
	}
}
