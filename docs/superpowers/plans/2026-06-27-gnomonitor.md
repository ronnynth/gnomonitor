# gnomonitor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a Gno-only real-time Prometheus exporter in `/Users/conan/blocknth/aiops/gnomonitor`.

**Architecture:** Start by copying the local `refer/storymonitor` project skeleton into `gnomonitor`, then remove EVM and CometBFT-specific code and replace it with one Gno HTTP polling checker. RPC parsing, gas aggregation, and validator block-signing window logic live inside the `gno` package; scheduler and HTTP serving stay close to the copied skeleton.

**Tech Stack:** Go 1.22, Prometheus Go client, `gopkg.in/yaml.v2`, `github.com/golang/glog`, Gno/TM2 libraries from `github.com/gnolang/gno`, standard `net/http` testing.

---

## Hard Constraints

- Do not import any module path from `/Users/conan/blocknth/aiops/refer`.
- Do not add `replace` directives that point to `/Users/conan/blocknth/aiops/refer`.
- Code may be copied from `refer/storymonitor` and `refer/tx-indexer` only by placing the needed code directly under `/Users/conan/blocknth/aiops/gnomonitor`.
- Keep the product lightweight: no persistent storage, no historical backfill, no tx-indexer server, no WebSocket subscription.
- Windowed signing metrics represent only blocks observed by the running process.

## File Structure

- `go.mod`: module `gnomonitor`, direct dependencies only.
- `main.go`: config loading, validation, HTTP `/metrics`, `/health`, pprof, scheduler startup, graceful shutdown.
- `config.yaml.example`: test13 sample config.
- `README.md`: build, run, config, metrics, Prometheus scrape guidance.
- `base/base.go`: Prometheus metrics and common label helpers.
- `conf/conf.go`: YAML config structs for Gno targets.
- `sched/sched.go`: controller that starts and stops one checker per Gno target.
- `gno/types.go`: minimal JSON response structs for TM2 RPC endpoints.
- `gno/rpc.go`: HTTP RPC client, endpoint timing, JSON decoding, URL construction.
- `gno/gas.go`: latest-block gas fee aggregation from Gno `std.Tx`.
- `gno/signing.go`: validator address merge, signing-window state, status counts, uptime.
- `gno/checker.go`: polling loop that joins RPC responses and records metrics.
- `gno/*_test.go`: focused unit and parser tests.

## Task 1: Copy Skeleton Into gnomonitor

**Files:**
- Create: `/Users/conan/blocknth/aiops/gnomonitor/base/base.go`
- Create: `/Users/conan/blocknth/aiops/gnomonitor/conf/conf.go`
- Create: `/Users/conan/blocknth/aiops/gnomonitor/main.go`
- Create: `/Users/conan/blocknth/aiops/gnomonitor/sched/sched.go`
- Create: `/Users/conan/blocknth/aiops/gnomonitor/config.yaml.example`
- Create: `/Users/conan/blocknth/aiops/gnomonitor/README.md`
- Create: `/Users/conan/blocknth/aiops/gnomonitor/go.mod`
- Create: `/Users/conan/blocknth/aiops/gnomonitor/go.sum`

- [ ] **Step 1: Copy the local skeleton files into the project**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
cp -R /Users/conan/blocknth/aiops/refer/storymonitor/base .
cp -R /Users/conan/blocknth/aiops/refer/storymonitor/conf .
cp -R /Users/conan/blocknth/aiops/refer/storymonitor/sched .
cp /Users/conan/blocknth/aiops/refer/storymonitor/main.go .
cp /Users/conan/blocknth/aiops/refer/storymonitor/config.yaml.example .
cp /Users/conan/blocknth/aiops/refer/storymonitor/README.md .
cp /Users/conan/blocknth/aiops/refer/storymonitor/go.mod .
cp /Users/conan/blocknth/aiops/refer/storymonitor/go.sum .
```

Expected: files exist directly under `/Users/conan/blocknth/aiops/gnomonitor`.

- [ ] **Step 2: Remove copied chain packages that are outside the Gno scope**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
rm -rf cometbft evm grafana-dashboard.json
```

Expected: `find . -maxdepth 2 -type d | sort` does not list `./cometbft` or `./evm`.

- [ ] **Step 3: Confirm the copied code does not import refer paths**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
rg -n --glob '*.go' --glob 'go.mod' --glob 'go.sum' '"refer/|github.com/gnolang/tx-indexer|/Users/conan/blocknth/aiops/refer|replace .*refer' .
```

Expected: no matches.

- [ ] **Step 4: Commit the skeleton copy**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add base conf sched main.go config.yaml.example README.md go.mod go.sum
git commit -m "chore: copy monitor skeleton"
```

Expected: commit succeeds.

## Task 2: Define Module and Gno Config

**Files:**
- Modify: `/Users/conan/blocknth/aiops/gnomonitor/go.mod`
- Modify: `/Users/conan/blocknth/aiops/gnomonitor/conf/conf.go`
- Modify: `/Users/conan/blocknth/aiops/gnomonitor/config.yaml.example`
- Test: `/Users/conan/blocknth/aiops/gnomonitor/conf/conf_test.go`

- [ ] **Step 1: Write failing config tests**

Create `/Users/conan/blocknth/aiops/gnomonitor/conf/conf_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./conf
```

Expected: FAIL because `Gno`, `ApplyDefaults`, and `HasTargets` are not defined.

- [ ] **Step 3: Replace module dependencies**

Replace `/Users/conan/blocknth/aiops/gnomonitor/go.mod` with:

```go
module gnomonitor

go 1.22.0

require (
	github.com/gnolang/gno v0.0.0-20260312093129-ef1836d36eb0
	github.com/golang/glog v1.2.0
	github.com/prometheus/client_golang v1.23.2
	gopkg.in/yaml.v2 v2.4.0
)
```

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go mod tidy
```

Expected: `go.sum` updates with Gno and Prometheus dependencies.

- [ ] **Step 4: Replace config structs**

Replace `/Users/conan/blocknth/aiops/gnomonitor/conf/conf.go` with:

```go
package conf

const (
	DefaultCheckSecond   = 5
	DefaultSigningWindow = 50
	DefaultProtocolName  = "gno"
)

type Gno struct {
	HostName              string   `yaml:"hostname" json:"hostname"`
	ChainName             string   `yaml:"chain_name" json:"chain_name"`
	ProtocolName          string   `yaml:"protocol_name" json:"protocol_name"`
	ChainId               string   `yaml:"chain_id" json:"chain_id"`
	NodeVersion           string   `yaml:"node_version" json:"node_version"`
	HttpURL               string   `yaml:"http_url" json:"http_url"`
	CheckSecond           int      `yaml:"check_second" json:"check_second"`
	SigningWindow         int      `yaml:"signing_window" json:"signing_window"`
	AutoDiscoverValidator bool     `yaml:"auto_discover_validator" json:"auto_discover_validator"`
	ValidatorAddresses    []string `yaml:"validator_addresses" json:"validator_addresses"`
}

func (g *Gno) ApplyDefaults() {
	if g.CheckSecond <= 0 {
		g.CheckSecond = DefaultCheckSecond
	}
	if g.SigningWindow <= 0 {
		g.SigningWindow = DefaultSigningWindow
	}
	if g.ProtocolName == "" {
		g.ProtocolName = DefaultProtocolName
	}
}

type NodeConfig struct {
	Gno []*Gno `yaml:"gno" json:"gno"`
}

func (n *NodeConfig) ApplyDefaults() {
	for _, target := range n.Gno {
		if target != nil {
			target.ApplyDefaults()
		}
	}
}

func (n *NodeConfig) HasTargets() bool {
	return len(n.Gno) > 0
}
```

- [ ] **Step 5: Replace example config**

Replace `/Users/conan/blocknth/aiops/gnomonitor/config.yaml.example` with:

```yaml
gno:
  - hostname: "gno-test13-rpc"
    http_url: "https://rpc.test13.testnets.gno.land"
    chain_name: "gno-test13"
    chain_id: ""
    node_version: ""
    protocol_name: "gno"
    check_second: 5
    signing_window: 50
    auto_discover_validator: true
    validator_addresses: []
```

- [ ] **Step 6: Run config tests**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./conf
```

Expected: PASS.

- [ ] **Step 7: Commit config and module changes**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add go.mod go.sum conf/conf.go conf/conf_test.go config.yaml.example
git commit -m "feat: define gno config"
```

Expected: commit succeeds.

## Task 3: Replace Prometheus Metrics

**Files:**
- Modify: `/Users/conan/blocknth/aiops/gnomonitor/base/base.go`
- Test: `/Users/conan/blocknth/aiops/gnomonitor/base/base_test.go`

- [ ] **Step 1: Write failing metric helper tests**

Create `/Users/conan/blocknth/aiops/gnomonitor/base/base_test.go`:

```go
package base

import "testing"

func TestLabelValues(t *testing.T) {
	checker := BaseChecker{
		ChainName:    "gno-test13",
		HostName:     "node-a",
		ChainId:      "test-13",
		NodeVersion:  "v1.0.0-rc.0",
		ProtocolName: "gno",
	}

	got := checker.LabelValues("extra")
	want := []string{"gno-test13", "node-a", "test-13", "v1.0.0-rc.0", "extra"}
	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./base
```

Expected: FAIL because `LabelValues` is not defined on the copied `BaseChecker`.

- [ ] **Step 3: Replace base metrics implementation**

Replace `/Users/conan/blocknth/aiops/gnomonitor/base/base.go` with:

```go
package base

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

var (
	InfoLabels      = []string{"chain_name", "hostname", "chain_id", "node_version"}
	EndpointLabels  = append(append([]string{}, InfoLabels...), "endpoint_type")
	RequestLabels   = append(append([]string{}, EndpointLabels...), "result")
	DenomLabels     = append(append([]string{}, InfoLabels...), "denom")
	ValidatorLabels = append(append([]string{}, InfoLabels...), "validator_address")

	NodeHealthStatus = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_health_status",
		Help: "Health status of Gno RPC endpoints (1=healthy, 0=unhealthy)",
	}, EndpointLabels)

	EndpointResponseTime = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_endpoint_response_time_milliseconds",
		Help: "Current response time for Gno RPC endpoints in milliseconds",
	}, EndpointLabels)

	EndpointResponseTimeHistogram = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gno_node_endpoint_response_time_histogram_milliseconds",
		Help:    "Histogram of Gno RPC endpoint response times in milliseconds",
		Buckets: []float64{1, 5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000, 10000},
	}, EndpointLabels)

	RPCRequestsTotal = prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "gno_node_rpc_requests_total",
		Help: "Total Gno RPC requests by endpoint and result",
	}, RequestLabels)

	LatestBlockHeight = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_latest_block_height",
		Help: "Latest consensus block height",
	}, InfoLabels)

	LatestBlockTimestamp = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_latest_block_timestamp_seconds",
		Help: "Latest block timestamp in seconds since epoch",
	}, InfoLabels)

	BlockDelaySeconds = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_block_delay_seconds",
		Help: "Delay from latest block time to collection time",
	}, InfoLabels)

	CatchingUp = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_catching_up",
		Help: "Whether the node reports it is catching up",
	}, InfoLabels)

	PeerCount = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_peer_count",
		Help: "Current peer count from net_info",
	}, InfoLabels)

	ValidatorCount = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_validator_count",
		Help: "Current validator count",
	}, InfoLabels)

	TotalVotingPower = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_total_voting_power",
		Help: "Current total voting power",
	}, InfoLabels)

	BlockTxs = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_block_txs",
		Help: "Transaction count in latest block",
	}, InfoLabels)

	TotalTxs = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_total_txs",
		Help: "Cumulative transaction count from latest block header",
	}, InfoLabels)

	GasWanted = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_gas_wanted",
		Help: "Gas wanted summed over latest block deliver transactions",
	}, InfoLabels)

	GasUsed = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_gas_used",
		Help: "Gas used summed over latest block deliver transactions",
	}, InfoLabels)

	GasFeeAmount = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_gas_fee_amount",
		Help: "Gas fee amount by denom in latest block",
	}, DenomLabels)

	BlockResultsAvailable = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_node_block_results_available",
		Help: "Whether block_results was available for the latest block",
	}, InfoLabels)

	ValidatorInSet = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_validator_in_set",
		Help: "Whether the monitored validator is currently in the validator set",
	}, ValidatorLabels)

	ValidatorSigningWindowCount = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_validator_signing_window_count",
		Help: "Current signing window count by validator and status",
	}, append(append([]string{}, ValidatorLabels...), "status"))

	ValidatorSigningUptimeRatio = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_validator_signing_uptime_ratio",
		Help: "Current signing uptime ratio over observed in-memory window",
	}, ValidatorLabels)

	ValidatorLastSignedTimestamp = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_validator_last_signed_timestamp_seconds",
		Help: "Last observed signing timestamp for validator",
	}, ValidatorLabels)

	ValidatorLastProposedTimestamp = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_validator_last_proposed_timestamp_seconds",
		Help: "Last observed proposal timestamp for validator",
	}, ValidatorLabels)

	ValidatorSigningWindowSlot = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "gno_validator_signing_window_slot",
		Help: "Current signing window slot state; offset 0 is newest",
	}, append(append([]string{}, ValidatorLabels...), "offset", "status"))
)

func init() {
	prometheus.MustRegister(NodeHealthStatus)
	prometheus.MustRegister(EndpointResponseTime)
	prometheus.MustRegister(EndpointResponseTimeHistogram)
	prometheus.MustRegister(RPCRequestsTotal)
	prometheus.MustRegister(LatestBlockHeight)
	prometheus.MustRegister(LatestBlockTimestamp)
	prometheus.MustRegister(BlockDelaySeconds)
	prometheus.MustRegister(CatchingUp)
	prometheus.MustRegister(PeerCount)
	prometheus.MustRegister(ValidatorCount)
	prometheus.MustRegister(TotalVotingPower)
	prometheus.MustRegister(BlockTxs)
	prometheus.MustRegister(TotalTxs)
	prometheus.MustRegister(GasWanted)
	prometheus.MustRegister(GasUsed)
	prometheus.MustRegister(GasFeeAmount)
	prometheus.MustRegister(BlockResultsAvailable)
	prometheus.MustRegister(ValidatorInSet)
	prometheus.MustRegister(ValidatorSigningWindowCount)
	prometheus.MustRegister(ValidatorSigningUptimeRatio)
	prometheus.MustRegister(ValidatorLastSignedTimestamp)
	prometheus.MustRegister(ValidatorLastProposedTimestamp)
	prometheus.MustRegister(ValidatorSigningWindowSlot)
}

type CheckerTrait interface {
	Start()
	GetChainName() string
	GetHostName() string
	GetChainId() string
	GetNodeVersion() string
}

type BaseChecker struct {
	ChainName    string
	HostName     string
	ChainId      string
	NodeVersion  string
	ProtocolName string
}

func (b *BaseChecker) LabelValues(extraLabels ...string) []string {
	values := []string{b.ChainName, b.HostName, b.ChainId, b.NodeVersion}
	return append(values, extraLabels...)
}

func (b *BaseChecker) ValidatorLabelValues(validator string, extraLabels ...string) []string {
	values := []string{b.ChainName, b.HostName, b.ChainId, b.NodeVersion, validator}
	return append(values, extraLabels...)
}

func (b *BaseChecker) RecordRequest(endpointType string, duration time.Duration, err error) {
	healthy := err == nil
	status := float64(0)
	result := "fail"
	if healthy {
		status = 1
		result = "success"
	}

	milliseconds := float64(duration.Milliseconds())
	NodeHealthStatus.WithLabelValues(b.LabelValues(endpointType)...).Set(status)
	EndpointResponseTime.WithLabelValues(b.LabelValues(endpointType)...).Set(milliseconds)
	EndpointResponseTimeHistogram.WithLabelValues(b.LabelValues(endpointType)...).Observe(milliseconds)
	RPCRequestsTotal.WithLabelValues(b.LabelValues(endpointType, result)...).Inc()
}

func CheckSecondToTicker(checkSecond int, defaultSeconds int) *time.Ticker {
	if checkSecond <= 0 {
		checkSecond = defaultSeconds
	}
	return time.NewTicker(time.Duration(checkSecond) * time.Second)
}

func WaitForContextOrTicker(ctx context.Context, ticker *time.Ticker) bool {
	select {
	case <-ctx.Done():
		return false
	case <-ticker.C:
		return true
	}
}
```

- [ ] **Step 4: Run base tests**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./base
```

Expected: PASS.

- [ ] **Step 5: Commit metrics replacement**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add base/base.go base/base_test.go
git commit -m "feat: define gno prometheus metrics"
```

Expected: commit succeeds.

## Task 4: Add Gno RPC Types and Client

**Files:**
- Create: `/Users/conan/blocknth/aiops/gnomonitor/gno/types.go`
- Create: `/Users/conan/blocknth/aiops/gnomonitor/gno/rpc.go`
- Test: `/Users/conan/blocknth/aiops/gnomonitor/gno/rpc_test.go`

- [ ] **Step 1: Write failing RPC client tests**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/rpc_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./gno
```

Expected: FAIL because package files are not implemented.

- [ ] **Step 3: Add RPC response types**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/types.go`:

```go
package gno

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

type StatusResponse struct {
	Result StatusResult `json:"result"`
	Error  *rpcError    `json:"error"`
}

type StatusResult struct {
	NodeInfo      NodeInfo      `json:"node_info"`
	SyncInfo      SyncInfo      `json:"sync_info"`
	ValidatorInfo ValidatorInfo `json:"validator_info"`
	BuildVersion  string        `json:"build_version"`
}

type NodeInfo struct {
	Network string `json:"network"`
	Version string `json:"version"`
	Moniker string `json:"moniker"`
}

type SyncInfo struct {
	LatestBlockHeight string `json:"latest_block_height"`
	LatestBlockTime   string `json:"latest_block_time"`
	CatchingUp        bool   `json:"catching_up"`
}

type ValidatorInfo struct {
	Address     string `json:"address"`
	VotingPower string `json:"voting_power"`
}

type NetInfoResponse struct {
	Result NetInfoResult `json:"result"`
	Error  *rpcError     `json:"error"`
}

type NetInfoResult struct {
	NPeers string `json:"n_peers"`
}

type ValidatorsResponse struct {
	Result ValidatorsResult `json:"result"`
	Error  *rpcError        `json:"error"`
}

type ValidatorsResult struct {
	BlockHeight string      `json:"block_height"`
	Validators []Validator `json:"validators"`
}

type Validator struct {
	Address     string `json:"address"`
	VotingPower string `json:"voting_power"`
}

type BlockResponse struct {
	Result BlockResult `json:"result"`
	Error  *rpcError   `json:"error"`
}

type BlockResult struct {
	BlockMeta BlockMeta `json:"block_meta"`
	Block     Block     `json:"block"`
}

type BlockMeta struct {
	Header Header `json:"header"`
}

type Block struct {
	Header Header   `json:"header"`
	Data   BlockData `json:"data"`
}

type BlockData struct {
	Txs []string `json:"txs"`
}

type Header struct {
	ChainID         string `json:"chain_id"`
	Height          string `json:"height"`
	Time            string `json:"time"`
	NumTxs          string `json:"num_txs"`
	TotalTxs        string `json:"total_txs"`
	ProposerAddress string `json:"proposer_address"`
}

type CommitResponse struct {
	Result CommitResult `json:"result"`
	Error  *rpcError    `json:"error"`
}

type CommitResult struct {
	SignedHeader SignedHeader `json:"signed_header"`
}

type SignedHeader struct {
	Header Header `json:"header"`
	Commit Commit `json:"commit"`
}

type Commit struct {
	Precommits []Precommit `json:"precommits"`
}

type Precommit struct {
	ValidatorAddress string `json:"validator_address"`
	Timestamp        string `json:"timestamp"`
}

type BlockResultsResponse struct {
	Result BlockResultsResult `json:"result"`
	Error  *rpcError          `json:"error"`
}

type BlockResultsResult struct {
	Height  string           `json:"height"`
	Results DeliverTxResults `json:"results"`
}

type DeliverTxResults struct {
	DeliverTx []DeliverTx `json:"deliver_tx"`
}

type DeliverTx struct {
	GasWanted string `json:"GasWanted"`
	GasUsed   string `json:"GasUsed"`
}
```

- [ ] **Step 4: Add HTTP RPC client**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/rpc.go`:

```go
package gno

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"gnomonitor/base"
)

type RPCClient struct {
	baseURL string
	http    *http.Client
	metrics *base.BaseChecker
}

func NewRPCClient(baseURL string, metrics *base.BaseChecker) *RPCClient {
	return &RPCClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		http: &http.Client{
			Timeout: 10 * time.Second,
		},
		metrics: metrics,
	}
}

func (c *RPCClient) Status(ctx context.Context) (*StatusResponse, error) {
	var out StatusResponse
	err := c.get(ctx, "status", "/status", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc status error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) NetInfo(ctx context.Context) (*NetInfoResponse, error) {
	var out NetInfoResponse
	err := c.get(ctx, "net_info", "/net_info", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc net_info error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) Validators(ctx context.Context) (*ValidatorsResponse, error) {
	var out ValidatorsResponse
	err := c.get(ctx, "validators", "/validators", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc validators error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) Block(ctx context.Context) (*BlockResponse, error) {
	var out BlockResponse
	err := c.get(ctx, "block", "/block", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc block error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) Commit(ctx context.Context) (*CommitResponse, error) {
	var out CommitResponse
	err := c.get(ctx, "commit", "/commit", nil, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc commit error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) BlockResults(ctx context.Context, height int64) (*BlockResultsResponse, error) {
	var out BlockResultsResponse
	params := url.Values{"height": []string{fmt.Sprintf("%d", height)}}
	err := c.get(ctx, "block_results", "/block_results", params, &out)
	if err == nil && out.Error != nil {
		err = fmt.Errorf("rpc block_results error %d: %s %s", out.Error.Code, out.Error.Message, out.Error.Data)
	}
	return &out, err
}

func (c *RPCClient) get(ctx context.Context, endpointType string, path string, params url.Values, out interface{}) error {
	endpoint := c.baseURL + path
	if len(params) > 0 {
		endpoint += "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		c.metrics.RecordRequest(endpointType, 0, err)
		return err
	}

	start := time.Now()
	resp, err := c.http.Do(req)
	duration := time.Since(start)
	if err != nil {
		c.metrics.RecordRequest(endpointType, duration, err)
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		err = fmt.Errorf("GET %s returned status %d", endpoint, resp.StatusCode)
		c.metrics.RecordRequest(endpointType, duration, err)
		return err
	}

	if err = json.NewDecoder(resp.Body).Decode(out); err != nil {
		c.metrics.RecordRequest(endpointType, duration, err)
		return err
	}

	c.metrics.RecordRequest(endpointType, duration, nil)
	return nil
}
```

- [ ] **Step 5: Run RPC tests**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./gno -run 'TestRPCClient'
```

Expected: PASS.

- [ ] **Step 6: Commit RPC client**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add gno/types.go gno/rpc.go gno/rpc_test.go
git commit -m "feat: add gno rpc client"
```

Expected: commit succeeds.

## Task 5: Implement Signing Window

**Files:**
- Create: `/Users/conan/blocknth/aiops/gnomonitor/gno/signing.go`
- Test: `/Users/conan/blocknth/aiops/gnomonitor/gno/signing_test.go`

- [ ] **Step 1: Write failing signing tests**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/signing_test.go`:

```go
package gno

import (
	"testing"
	"time"
)

func TestMergeValidatorAddresses(t *testing.T) {
	got := MergeValidatorAddresses([]string{"g1a", "", "g1b", "g1a"}, "g1c")
	want := []string{"g1a", "g1b", "g1c"}
	if len(got) != len(want) {
		t.Fatalf("len(got) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestSigningWindowCountsAndUptime(t *testing.T) {
	w := NewSigningWindow(3)
	now := time.Unix(100, 0)

	w.Append(SigningObservation{Height: 1, Status: StatusSigned, Timestamp: now})
	w.Append(SigningObservation{Height: 2, Status: StatusMissed, Timestamp: now.Add(time.Second)})
	w.Append(SigningObservation{Height: 3, Status: StatusProposed, Timestamp: now.Add(2 * time.Second)})
	w.Append(SigningObservation{Height: 4, Status: StatusNotInSet, Timestamp: now.Add(3 * time.Second)})

	counts := w.Counts()
	if counts[StatusSigned] != 0 {
		t.Fatalf("signed count = %d, want 0 after trim", counts[StatusSigned])
	}
	if counts[StatusMissed] != 1 {
		t.Fatalf("missed count = %d, want 1", counts[StatusMissed])
	}
	if counts[StatusProposed] != 1 {
		t.Fatalf("proposed count = %d, want 1", counts[StatusProposed])
	}
	if counts[StatusNotInSet] != 1 {
		t.Fatalf("not_in_set count = %d, want 1", counts[StatusNotInSet])
	}

	if got := w.UptimeRatio(); got != 0.5 {
		t.Fatalf("uptime = %.2f, want 0.50", got)
	}
}

func TestClassifySigningStatus(t *testing.T) {
	validators := map[string]bool{"g1a": true}
	precommits := map[string]time.Time{"g1a": time.Unix(100, 0)}

	if got := ClassifySigningStatus("g1a", "g1b", validators, precommits); got != StatusSigned {
		t.Fatalf("status = %s, want signed", got)
	}
	if got := ClassifySigningStatus("g1a", "g1a", validators, precommits); got != StatusProposed {
		t.Fatalf("status = %s, want proposed", got)
	}
	if got := ClassifySigningStatus("g1b", "g1a", validators, precommits); got != StatusNotInSet {
		t.Fatalf("status = %s, want not_in_set", got)
	}
	if got := ClassifySigningStatus("g1a", "g1b", validators, map[string]time.Time{}); got != StatusMissed {
		t.Fatalf("status = %s, want missed", got)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./gno -run 'TestMergeValidatorAddresses|TestSigningWindow|TestClassify'
```

Expected: FAIL because signing functions are not defined.

- [ ] **Step 3: Add signing implementation**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/signing.go`:

```go
package gno

import (
	"sort"
	"strings"
	"time"
)

const (
	StatusSigned   = "signed"
	StatusMissed   = "missed"
	StatusProposed = "proposed"
	StatusNotInSet = "not_in_set"
)

var SigningStatuses = []string{StatusSigned, StatusMissed, StatusProposed, StatusNotInSet}

type SigningObservation struct {
	Height    int64
	Status    string
	Timestamp time.Time
}

type SigningWindow struct {
	limit int
	items []SigningObservation
}

func NewSigningWindow(limit int) *SigningWindow {
	if limit <= 0 {
		limit = 50
	}
	return &SigningWindow{limit: limit, items: make([]SigningObservation, 0, limit)}
}

func (w *SigningWindow) Append(obs SigningObservation) {
	if len(w.items) > 0 && w.items[len(w.items)-1].Height == obs.Height {
		w.items[len(w.items)-1] = obs
		return
	}
	w.items = append(w.items, obs)
	if len(w.items) > w.limit {
		w.items = append([]SigningObservation{}, w.items[len(w.items)-w.limit:]...)
	}
}

func (w *SigningWindow) Counts() map[string]int {
	counts := map[string]int{
		StatusSigned:   0,
		StatusMissed:   0,
		StatusProposed: 0,
		StatusNotInSet: 0,
	}
	for _, item := range w.items {
		counts[item.Status]++
	}
	return counts
}

func (w *SigningWindow) UptimeRatio() float64 {
	counts := w.Counts()
	success := counts[StatusSigned] + counts[StatusProposed]
	denominator := success + counts[StatusMissed]
	if denominator == 0 {
		return 0
	}
	return float64(success) / float64(denominator)
}

func (w *SigningWindow) SlotsNewestFirst() []SigningObservation {
	out := make([]SigningObservation, 0, len(w.items))
	for i := len(w.items) - 1; i >= 0; i-- {
		out = append(out, w.items[i])
	}
	return out
}

func MergeValidatorAddresses(configured []string, discovered string) []string {
	seen := make(map[string]bool)
	out := make([]string, 0, len(configured)+1)

	for _, addr := range configured {
		addr = strings.TrimSpace(addr)
		if addr == "" || seen[addr] {
			continue
		}
		seen[addr] = true
		out = append(out, addr)
	}

	discovered = strings.TrimSpace(discovered)
	if discovered != "" && !seen[discovered] {
		out = append(out, discovered)
	}

	return out
}

func ClassifySigningStatus(validator string, proposer string, validators map[string]bool, precommits map[string]time.Time) string {
	if !validators[validator] {
		return StatusNotInSet
	}
	if validator == proposer {
		return StatusProposed
	}
	if _, ok := precommits[validator]; ok {
		return StatusSigned
	}
	return StatusMissed
}

func ValidatorSetMap(validators []Validator) map[string]bool {
	out := make(map[string]bool, len(validators))
	for _, validator := range validators {
		if validator.Address != "" {
			out[validator.Address] = true
		}
	}
	return out
}

func PrecommitMap(precommits []Precommit) map[string]time.Time {
	out := make(map[string]time.Time, len(precommits))
	for _, precommit := range precommits {
		if precommit.ValidatorAddress == "" {
			continue
		}
		ts, err := time.Parse(time.RFC3339Nano, precommit.Timestamp)
		if err != nil {
			ts = time.Time{}
		}
		out[precommit.ValidatorAddress] = ts
	}
	return out
}

func SortedStatuses() []string {
	statuses := append([]string{}, SigningStatuses...)
	sort.Strings(statuses)
	return statuses
}
```

- [ ] **Step 4: Run signing tests**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./gno -run 'TestMergeValidatorAddresses|TestSigningWindow|TestClassify'
```

Expected: PASS.

- [ ] **Step 5: Commit signing logic**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add gno/signing.go gno/signing_test.go
git commit -m "feat: add validator signing window"
```

Expected: commit succeeds.

## Task 6: Implement Latest Block Gas Aggregation

**Files:**
- Create: `/Users/conan/blocknth/aiops/gnomonitor/gno/gas.go`
- Test: `/Users/conan/blocknth/aiops/gnomonitor/gno/gas_test.go`

- [ ] **Step 1: Write failing gas tests**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/gas_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./gno -run 'TestSummarizeBlockResults'
```

Expected: FAIL because `SummarizeBlockResults` is not defined.

- [ ] **Step 3: Add gas aggregation**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/gas.go`:

```go
package gno

import (
	"encoding/base64"
	"strconv"

	"github.com/gnolang/gno/tm2/pkg/amino"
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
```

- [ ] **Step 4: Run gas tests**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./gno -run 'TestSummarizeBlockResults'
```

Expected: PASS.

- [ ] **Step 5: Run module tests because Gno dependencies are now used**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./...
```

Expected: packages with implemented code pass; packages still referencing copied `storymonitor` imports may fail until Task 7 and Task 8.

- [ ] **Step 6: Commit gas aggregation**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add gno/gas.go gno/gas_test.go go.mod go.sum
git commit -m "feat: summarize latest block gas"
```

Expected: commit succeeds.

## Task 7: Replace Scheduler With Gno Controller

**Files:**
- Modify: `/Users/conan/blocknth/aiops/gnomonitor/sched/sched.go`
- Test: `/Users/conan/blocknth/aiops/gnomonitor/sched/sched_test.go`

- [ ] **Step 1: Write failing scheduler test**

Create `/Users/conan/blocknth/aiops/gnomonitor/sched/sched_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./sched
```

Expected: FAIL because copied scheduler imports removed packages.

- [ ] **Step 3: Replace scheduler**

Replace `/Users/conan/blocknth/aiops/gnomonitor/sched/sched.go` with:

```go
package sched

import (
	"context"
	"sync"

	"gnomonitor/base"
	"gnomonitor/conf"
	"gnomonitor/gno"

	"github.com/golang/glog"
)

type Controller struct {
	ctx      context.Context
	cancel   context.CancelFunc
	checkers []base.CheckerTrait
	conf     *conf.NodeConfig
	wg       sync.WaitGroup
	stopped  bool
	mu       sync.RWMutex
}

func NewController(parent context.Context, config *conf.NodeConfig) *Controller {
	ctx, cancel := context.WithCancel(parent)
	controller := &Controller{
		ctx:    ctx,
		cancel: cancel,
		conf:   config,
	}

	for i, gnoConf := range config.Gno {
		if gnoConf == nil {
			glog.Errorf("gno config[%d] is nil, skipping", i)
			continue
		}
		gnoConf.ApplyDefaults()
		checker := gno.NewChecker(ctx, gnoConf)
		controller.checkers = append(controller.checkers, checker)
	}

	return controller
}

func (c *Controller) Start() {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		glog.Warning("controller is already stopped")
		return
	}
	c.mu.Unlock()

	for _, checker := range c.checkers {
		if checker == nil {
			continue
		}
		c.wg.Add(1)
		go c.startChecker(checker)
	}
}

func (c *Controller) startChecker(checker base.CheckerTrait) {
	defer c.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			glog.Errorf("checker %s (%s) panic recovered: %v", checker.GetHostName(), checker.GetChainName(), r)
		}
	}()
	checker.Start()
}

func (c *Controller) Stop() {
	c.mu.Lock()
	if c.stopped {
		c.mu.Unlock()
		return
	}
	c.stopped = true
	c.mu.Unlock()

	c.cancel()
	c.wg.Wait()
}

func (c *Controller) IsStopped() bool {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.stopped
}

func (c *Controller) GetStats() map[string]interface{} {
	return map[string]interface{}{
		"total_checkers": len(c.checkers),
		"gno_checkers":   len(c.conf.Gno),
		"stopped":        c.IsStopped(),
	}
}
```

- [ ] **Step 4: Add temporary checker stub so scheduler compiles**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/checker.go`:

```go
package gno

import (
	"context"

	"gnomonitor/base"
	"gnomonitor/conf"
)

type Checker struct {
	*conf.Gno
	base.BaseChecker
	ctx context.Context
}

func NewChecker(ctx context.Context, cfg *conf.Gno) *Checker {
	return &Checker{
		ctx: ctx,
		Gno: cfg,
		BaseChecker: base.BaseChecker{
			ChainName:    cfg.ChainName,
			HostName:     cfg.HostName,
			ChainId:      cfg.ChainId,
			NodeVersion:  cfg.NodeVersion,
			ProtocolName: cfg.ProtocolName,
		},
	}
}

func (c *Checker) Start() {}

func (c *Checker) GetChainName() string { return c.ChainName }
func (c *Checker) GetHostName() string  { return c.HostName }
func (c *Checker) GetChainId() string   { return c.ChainId }
func (c *Checker) GetNodeVersion() string {
	return c.NodeVersion
}
```

- [ ] **Step 5: Run scheduler tests**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./sched
```

Expected: PASS.

- [ ] **Step 6: Commit scheduler replacement**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add sched/sched.go sched/sched_test.go gno/checker.go
git commit -m "feat: wire gno scheduler"
```

Expected: commit succeeds.

## Task 8: Implement Gno Polling Checker

**Files:**
- Modify: `/Users/conan/blocknth/aiops/gnomonitor/gno/checker.go`
- Test: `/Users/conan/blocknth/aiops/gnomonitor/gno/checker_test.go`

- [ ] **Step 1: Write failing checker tests**

Create `/Users/conan/blocknth/aiops/gnomonitor/gno/checker_test.go`:

```go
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
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./gno -run TestCheckerPollOnceUpdatesMetadata
```

Expected: FAIL because `PollOnce` is not defined.

- [ ] **Step 3: Replace checker implementation**

Replace `/Users/conan/blocknth/aiops/gnomonitor/gno/checker.go` with:

```go
package gno

import (
	"context"
	"strconv"
	"time"

	"gnomonitor/base"
	"gnomonitor/conf"

	"github.com/golang/glog"
)

type Checker struct {
	*conf.Gno
	base.BaseChecker

	ctx                context.Context
	client             *RPCClient
	validatorAddresses []string
	windows            map[string]*SigningWindow
	lastHeight         int64
}

func NewChecker(ctx context.Context, cfg *conf.Gno) *Checker {
	cfg.ApplyDefaults()
	checker := &Checker{
		ctx:                ctx,
		Gno:                cfg,
		validatorAddresses: MergeValidatorAddresses(cfg.ValidatorAddresses, ""),
		windows:            make(map[string]*SigningWindow),
		BaseChecker: base.BaseChecker{
			ChainName:    cfg.ChainName,
			HostName:     cfg.HostName,
			ChainId:      cfg.ChainId,
			NodeVersion:  cfg.NodeVersion,
			ProtocolName: cfg.ProtocolName,
		},
	}
	checker.client = NewRPCClient(cfg.HttpURL, &checker.BaseChecker)
	checker.ensureWindows()
	return checker
}

func (c *Checker) Start() {
	ticker := base.CheckSecondToTicker(c.CheckSecond, conf.DefaultCheckSecond)
	defer ticker.Stop()

	if err := c.PollOnce(c.ctx); err != nil {
		glog.Errorf("[gno] initial poll failed for %s: %v", c.HostName, err)
	}

	for base.WaitForContextOrTicker(c.ctx, ticker) {
		if err := c.PollOnce(c.ctx); err != nil {
			glog.Errorf("[gno] poll failed for %s: %v", c.HostName, err)
		}
	}
}

func (c *Checker) PollOnce(ctx context.Context) error {
	status, err := c.client.Status(ctx)
	if err != nil {
		return err
	}

	c.ChainId = status.Result.NodeInfo.Network
	c.NodeVersion = status.Result.NodeInfo.Version
	c.BaseChecker.ChainId = c.ChainId
	c.BaseChecker.NodeVersion = c.NodeVersion

	discovered := ""
	if c.AutoDiscoverValidator {
		discovered = status.Result.ValidatorInfo.Address
	}
	c.validatorAddresses = MergeValidatorAddresses(c.ValidatorAddresses, discovered)
	c.ensureWindows()

	latestHeight, _ := strconv.ParseInt(status.Result.SyncInfo.LatestBlockHeight, 10, 64)
	latestTime, _ := time.Parse(time.RFC3339Nano, status.Result.SyncInfo.LatestBlockTime)
	base.LatestBlockHeight.WithLabelValues(c.LabelValues()...).Set(float64(latestHeight))
	if !latestTime.IsZero() {
		base.LatestBlockTimestamp.WithLabelValues(c.LabelValues()...).Set(float64(latestTime.Unix()))
		base.BlockDelaySeconds.WithLabelValues(c.LabelValues()...).Set(time.Since(latestTime).Seconds())
	}
	if status.Result.SyncInfo.CatchingUp {
		base.CatchingUp.WithLabelValues(c.LabelValues()...).Set(1)
	} else {
		base.CatchingUp.WithLabelValues(c.LabelValues()...).Set(0)
	}

	if netInfo, err := c.client.NetInfo(ctx); err == nil {
		if peers, parseErr := strconv.ParseFloat(netInfo.Result.NPeers, 64); parseErr == nil {
			base.PeerCount.WithLabelValues(c.LabelValues()...).Set(peers)
		}
	}

	validators, validatorsErr := c.client.Validators(ctx)
	if validatorsErr == nil {
		c.recordValidators(validators)
	}

	block, blockErr := c.client.Block(ctx)
	if blockErr != nil {
		return blockErr
	}
	header := block.Result.Block.Header
	blockHeight, _ := strconv.ParseInt(header.Height, 10, 64)
	numTxs, _ := strconv.ParseFloat(header.NumTxs, 64)
	totalTxs, _ := strconv.ParseFloat(header.TotalTxs, 64)
	base.BlockTxs.WithLabelValues(c.LabelValues()...).Set(numTxs)
	base.TotalTxs.WithLabelValues(c.LabelValues()...).Set(totalTxs)

	for denom, amount := range SummarizeGasFees(block.Result.Block.Data.Txs) {
		base.GasFeeAmount.WithLabelValues(c.LabelValues(denom)...).Set(float64(amount))
	}

	commit, commitErr := c.client.Commit(ctx)
	if validatorsErr == nil && commitErr == nil && blockHeight > 0 && blockHeight != c.lastHeight {
		c.recordSigning(blockHeight, header.ProposerAddress, validators, commit)
		c.lastHeight = blockHeight
	}

	if numTxs > 0 {
		if results, err := c.client.BlockResults(ctx, blockHeight); err == nil {
			summary := SummarizeBlockResults(results)
			base.GasWanted.WithLabelValues(c.LabelValues()...).Set(float64(summary.GasWanted))
			base.GasUsed.WithLabelValues(c.LabelValues()...).Set(float64(summary.GasUsed))
			base.BlockResultsAvailable.WithLabelValues(c.LabelValues()...).Set(1)
		} else {
			base.BlockResultsAvailable.WithLabelValues(c.LabelValues()...).Set(0)
		}
	} else {
		base.BlockResultsAvailable.WithLabelValues(c.LabelValues()...).Set(1)
		base.GasWanted.WithLabelValues(c.LabelValues()...).Set(0)
		base.GasUsed.WithLabelValues(c.LabelValues()...).Set(0)
	}

	return nil
}

func (c *Checker) recordValidators(validators *ValidatorsResponse) {
	totalPower := float64(0)
	set := ValidatorSetMap(validators.Result.Validators)
	for _, validator := range validators.Result.Validators {
		if power, err := strconv.ParseFloat(validator.VotingPower, 64); err == nil {
			totalPower += power
		}
	}
	base.ValidatorCount.WithLabelValues(c.LabelValues()...).Set(float64(len(validators.Result.Validators)))
	base.TotalVotingPower.WithLabelValues(c.LabelValues()...).Set(totalPower)

	for _, addr := range c.validatorAddresses {
		inSet := float64(0)
		if set[addr] {
			inSet = 1
		}
		base.ValidatorInSet.WithLabelValues(c.ValidatorLabelValues(addr)...).Set(inSet)
	}
}

func (c *Checker) recordSigning(height int64, proposer string, validators *ValidatorsResponse, commit *CommitResponse) {
	set := ValidatorSetMap(validators.Result.Validators)
	precommits := PrecommitMap(commit.Result.SignedHeader.Commit.Precommits)
	blockTime := time.Now()

	for _, addr := range c.validatorAddresses {
		status := ClassifySigningStatus(addr, proposer, set, precommits)
		if ts, ok := precommits[addr]; ok && !ts.IsZero() {
			blockTime = ts
		}

		c.windows[addr].Append(SigningObservation{Height: height, Status: status, Timestamp: blockTime})
		c.exportSigningMetrics(addr)

		if status == StatusSigned || status == StatusProposed {
			base.ValidatorLastSignedTimestamp.WithLabelValues(c.ValidatorLabelValues(addr)...).Set(float64(blockTime.Unix()))
		}
		if status == StatusProposed {
			base.ValidatorLastProposedTimestamp.WithLabelValues(c.ValidatorLabelValues(addr)...).Set(float64(blockTime.Unix()))
		}
	}
}

func (c *Checker) exportSigningMetrics(addr string) {
	window := c.windows[addr]
	counts := window.Counts()
	for _, status := range SigningStatuses {
		base.ValidatorSigningWindowCount.WithLabelValues(c.ValidatorLabelValues(addr, status)...).Set(float64(counts[status]))
	}
	base.ValidatorSigningUptimeRatio.WithLabelValues(c.ValidatorLabelValues(addr)...).Set(window.UptimeRatio())

	slots := window.SlotsNewestFirst()
	for offset, slot := range slots {
		for _, status := range SigningStatuses {
			value := float64(0)
			if slot.Status == status {
				value = 1
			}
			base.ValidatorSigningWindowSlot.WithLabelValues(c.ValidatorLabelValues(addr, strconv.Itoa(offset), status)...).Set(value)
		}
	}
}

func (c *Checker) ensureWindows() {
	for _, addr := range c.validatorAddresses {
		if _, ok := c.windows[addr]; !ok {
			c.windows[addr] = NewSigningWindow(c.SigningWindow)
		}
	}
}

func (c *Checker) GetChainName() string { return c.ChainName }
func (c *Checker) GetHostName() string  { return c.HostName }
func (c *Checker) GetChainId() string   { return c.ChainId }
func (c *Checker) GetNodeVersion() string {
	return c.NodeVersion
}
```

- [ ] **Step 4: Run checker test**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./gno -run TestCheckerPollOnceUpdatesMetadata
```

Expected: PASS.

- [ ] **Step 5: Commit checker implementation**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add gno/checker.go gno/checker_test.go
git commit -m "feat: poll gno metrics"
```

Expected: commit succeeds.

## Task 9: Update Main Program Validation

**Files:**
- Modify: `/Users/conan/blocknth/aiops/gnomonitor/main.go`

- [ ] **Step 1: Replace main program**

Replace `/Users/conan/blocknth/aiops/gnomonitor/main.go` with:

```go
package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	_ "net/http/pprof"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "gnomonitor/base"
	"gnomonitor/conf"
	"gnomonitor/sched"

	"github.com/golang/glog"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"gopkg.in/yaml.v2"
)

var (
	confPath string
	appConf  = conf.NodeConfig{}
)

func init() {
	flag.StringVar(&confPath, "conf", "./config.yaml", "config file path")
	flag.Parse()
}

func loadConf(path string) error {
	yamlFile, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file %s: %w", path, err)
	}
	if err := yaml.Unmarshal(yamlFile, &appConf); err != nil {
		return fmt.Errorf("failed to parse config file %s: %w", path, err)
	}
	appConf.ApplyDefaults()
	if err := validateConfig(&appConf); err != nil {
		return fmt.Errorf("invalid config: %w", err)
	}
	return nil
}

func validateConfig(config *conf.NodeConfig) error {
	if !config.HasTargets() {
		return fmt.Errorf("no gno monitoring targets configured")
	}
	for i, target := range config.Gno {
		if target == nil {
			return fmt.Errorf("gno[%d]: target is nil", i)
		}
		if target.HostName == "" {
			return fmt.Errorf("gno[%d]: hostname is required", i)
		}
		if target.HttpURL == "" {
			return fmt.Errorf("gno[%d]: http_url is required", i)
		}
		if target.ChainName == "" {
			return fmt.Errorf("gno[%d]: chain_name is required", i)
		}
	}
	return nil
}

func setupHTTPServer() *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("OK"))
	})
	return &http.Server{
		Addr:         ":3002",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  30 * time.Second,
	}
}

func startPprofServer() {
	pprofServer := &http.Server{
		Addr:         "localhost:6062",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
	go func() {
		if err := pprofServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			glog.Errorf("pprof server error: %v", err)
		}
	}()
}

func gracefulShutdown(ctx context.Context, cancel context.CancelFunc, controller *sched.Controller, server *http.Server) {
	term := make(chan os.Signal, 1)
	signal.Notify(term, os.Interrupt, syscall.SIGTERM, syscall.SIGQUIT)
	sig := <-term
	glog.Infof("received signal %v, starting graceful shutdown", sig)

	shutdownCtx, shutdownCancel := context.WithTimeout(ctx, 30*time.Second)
	defer shutdownCancel()

	controller.Stop()
	cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		glog.Errorf("server shutdown error: %v", err)
	}
}

func main() {
	defer glog.Flush()

	if err := loadConf(confPath); err != nil {
		glog.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	controller := sched.NewController(ctx, &appConf)
	server := setupHTTPServer()
	startPprofServer()
	go gracefulShutdown(ctx, cancel, controller, server)

	controller.Start()
	glog.Infof("HTTP server listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		glog.Errorf("HTTP server error: %v", err)
	}
}
```

- [ ] **Step 2: Run all tests**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./...
```

Expected: PASS.

- [ ] **Step 3: Build binary**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go build -o gnomonitor main.go
```

Expected: binary `./gnomonitor` is created.

- [ ] **Step 4: Commit main program**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git add main.go
git commit -m "feat: run gnomonitor server"
```

Expected: commit succeeds.

## Task 10: Documentation and Smoke Test

**Files:**
- Modify: `/Users/conan/blocknth/aiops/gnomonitor/README.md`

- [ ] **Step 1: Replace README**

Replace `/Users/conan/blocknth/aiops/gnomonitor/README.md` with:

````markdown
# gnomonitor

`gnomonitor` is a lightweight real-time Prometheus exporter for Gno/TM2 RPC nodes.

It polls Gno RPC endpoints and exports node health, latest block status, latest-block gas metrics, and in-memory validator block-signing window metrics.

## Scope

- Real-time RPC polling only.
- No persistent storage.
- No historical backfill.
- No tx-indexer server.
- No imports from local `refer/` repositories.

## Build

```bash
go mod download
go build -o gnomonitor main.go
```

## Configure

Create `config.yaml`:

```yaml
gno:
  - hostname: "gno-test13-rpc"
    http_url: "https://rpc.test13.testnets.gno.land"
    chain_name: "gno-test13"
    chain_id: ""
    node_version: ""
    protocol_name: "gno"
    check_second: 5
    signing_window: 50
    auto_discover_validator: true
    validator_addresses: []
```

`validator_addresses` accepts multiple Gno validator addresses. If `auto_discover_validator` is true, the checker also adds `/status.validator_info.address` when it exists.

## Run

```bash
./gnomonitor -conf ./config.yaml -logtostderr=true -v=5
```

Endpoints:

- Metrics: `http://localhost:3002/metrics`
- Health: `http://localhost:3002/health`
- pprof: `http://localhost:6062/debug/pprof/`

## Metrics

Node health:

- `gno_node_health_status`
- `gno_node_endpoint_response_time_milliseconds`
- `gno_node_endpoint_response_time_histogram_milliseconds`
- `gno_node_rpc_requests_total`
- `gno_node_latest_block_height`
- `gno_node_latest_block_timestamp_seconds`
- `gno_node_block_delay_seconds`
- `gno_node_catching_up`
- `gno_node_peer_count`
- `gno_node_validator_count`
- `gno_node_total_voting_power`

Latest block gas:

- `gno_node_block_txs`
- `gno_node_total_txs`
- `gno_node_gas_wanted`
- `gno_node_gas_used`
- `gno_node_gas_fee_amount`
- `gno_node_block_results_available`

Validator signing:

- `gno_validator_in_set`
- `gno_validator_signing_window_count`
- `gno_validator_signing_uptime_ratio`
- `gno_validator_last_signed_timestamp_seconds`
- `gno_validator_last_proposed_timestamp_seconds`
- `gno_validator_signing_window_slot`

Signing window metrics are in-memory only. They start empty each time the process starts and grow as new blocks are observed.

## Prometheus

```yaml
scrape_configs:
  - job_name: "gno-nodes"
    static_configs:
      - targets: ["localhost:3002"]
    scrape_interval: 15s
    metrics_path: /metrics
```
````

- [ ] **Step 2: Run tests and build**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./...
go build -o gnomonitor main.go
```

Expected: both commands succeed.

- [ ] **Step 3: Run local smoke test against test13**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
cp config.yaml.example config.yaml
./gnomonitor -conf ./config.yaml -logtostderr=true -v=2 &
APP_PID=$!
sleep 12
curl -fsS http://localhost:3002/health
curl -fsS http://localhost:3002/metrics | rg 'gno_node_latest_block_height|gno_node_health_status|gno_validator'
kill $APP_PID
wait $APP_PID || true
```

Expected:

- `/health` prints `OK`.
- `/metrics` contains `gno_node_latest_block_height`.
- `/metrics` contains `gno_node_health_status`.
- If a validator address is configured or auto-discovered, `/metrics` contains `gno_validator` metrics.

- [ ] **Step 4: Verify forbidden imports are absent**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
rg -n --glob '*.go' --glob 'go.mod' --glob 'go.sum' '"refer/|github.com/gnolang/tx-indexer|/Users/conan/blocknth/aiops/refer|replace .*refer' .
```

Expected: no matches.

- [ ] **Step 5: Commit docs and smoke-test cleanup**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
rm -f config.yaml gnomonitor
git add README.md
git commit -m "docs: describe gnomonitor usage"
```

Expected: commit succeeds.

## Final Verification

- [ ] **Step 1: Run the complete test suite**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go test ./...
```

Expected: PASS.

- [ ] **Step 2: Build the final binary**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
go build -o gnomonitor main.go
```

Expected: binary builds successfully.

- [ ] **Step 3: Confirm working tree is clean except the binary if it is intentionally kept**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
git status --short
```

Expected: no source changes. If `gnomonitor` appears as an untracked binary, remove it with `rm -f gnomonitor`.

- [ ] **Step 4: Confirm no forbidden local reference imports**

Run:

```bash
cd /Users/conan/blocknth/aiops/gnomonitor
rg -n --glob '*.go' --glob 'go.mod' --glob 'go.sum' '"refer/|github.com/gnolang/tx-indexer|/Users/conan/blocknth/aiops/refer|replace .*refer' .
```

Expected: no matches.
