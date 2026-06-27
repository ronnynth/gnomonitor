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
