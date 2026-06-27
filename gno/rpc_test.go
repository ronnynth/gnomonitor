package gno

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gnomonitor/base"
)

func TestRPCClientStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/status" {
			t.Fatalf("path = %s, want /status", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"node_info":{"network":"test-13","version":"v1.0.0-rc.0"},"sync_info":{"latest_block_height":"12","latest_block_time":"2026-06-27T04:15:39Z","catching_up":false},"validator_info":{"address":"g1abc","voting_power":"10"}}}`))
	}))
	defer server.Close()

	client := NewRPCClient(server.URL, &base.BaseChecker{})
	status, err := client.Status(context.Background())
	if err != nil {
		t.Fatalf("Status returned error: %v", err)
	}
	if status.Result.NodeInfo.Network != "test-13" {
		t.Fatalf("network = %q, want test-13", status.Result.NodeInfo.Network)
	}
	if status.Result.SyncInfo.LatestBlockHeight != "12" {
		t.Fatalf("height = %q, want 12", status.Result.SyncInfo.LatestBlockHeight)
	}
}

func TestRPCClientBlockResultsHeightQuery(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/block_results" {
			t.Fatalf("path = %s, want /block_results", r.URL.Path)
		}
		if r.URL.Query().Get("height") != "42" {
			t.Fatalf("height query = %q, want 42", r.URL.Query().Get("height"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","result":{"height":"42","results":{"deliver_tx":[{"ResponseBase":{"Error":null},"GasWanted":"7","GasUsed":"6"}]}}}`))
	}))
	defer server.Close()

	client := NewRPCClient(server.URL, &base.BaseChecker{})
	results, err := client.BlockResults(context.Background(), 42)
	if err != nil {
		t.Fatalf("BlockResults returned error: %v", err)
	}
	if results.Result.Height != "42" {
		t.Fatalf("height = %q, want 42", results.Result.Height)
	}
}

func TestRPCClientBlockResultsRPCError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":"","error":{"code":-32603,"message":"Internal error","data":"Could not find results for height #42"}}`))
	}))
	defer server.Close()

	client := NewRPCClient(server.URL, &base.BaseChecker{})
	if _, err := client.BlockResults(context.Background(), 42); err == nil {
		t.Fatal("BlockResults returned nil error, want JSON-RPC error")
	}
}
