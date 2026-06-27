package conf

import "testing"

func TestGnoDefaults(t *testing.T) {
	cfg := &Gno{
		HostName:  "gno-test13-rpc",
		HttpURL:   "https://rpc.test13.testnets.gno.land",
		ChainName: "gno-test13",
	}

	cfg.ApplyDefaults()

	if cfg.CheckSecond != 5 {
		t.Fatalf("CheckSecond = %d, want 5", cfg.CheckSecond)
	}
	if cfg.SigningWindow != 50 {
		t.Fatalf("SigningWindow = %d, want 50", cfg.SigningWindow)
	}
	if cfg.ProtocolName != "gno" {
		t.Fatalf("ProtocolName = %q, want gno", cfg.ProtocolName)
	}
}

func TestNodeConfigHasTargets(t *testing.T) {
	cfg := &NodeConfig{}
	if cfg.HasTargets() {
		t.Fatal("empty config should not have targets")
	}

	cfg.Gno = []*Gno{{HostName: "node", HttpURL: "http://127.0.0.1:26657", ChainName: "gno"}}
	if !cfg.HasTargets() {
		t.Fatal("config with one Gno target should have targets")
	}
}
