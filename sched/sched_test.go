package sched

import (
	"context"
	"testing"

	"gnomonitor/conf"
)

func TestNewControllerCreatesGnoCheckers(t *testing.T) {
	cfg := &conf.NodeConfig{
		Gno: []*conf.Gno{
			{HostName: "node-a", HttpURL: "http://127.0.0.1:26657", ChainName: "gno-a"},
			{HostName: "node-b", HttpURL: "http://127.0.0.1:26658", ChainName: "gno-b"},
		},
	}

	controller := NewController(context.Background(), cfg)
	stats := controller.GetStats()
	if stats["total_checkers"] != 2 {
		t.Fatalf("total_checkers = %v, want 2", stats["total_checkers"])
	}
	if stats["gno_checkers"] != 2 {
		t.Fatalf("gno_checkers = %v, want 2", stats["gno_checkers"])
	}
}
