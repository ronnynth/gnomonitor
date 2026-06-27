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

Cross-compile for Ubuntu/Linux amd64:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o dist/gnomonitor-linux-amd64 main.go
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
./gnomonitor -conf ./config.yaml -listen.addr :3002 -pprof.addr localhost:6062 -logtostderr=true -v=5
```

Common server example:

```bash
./gnomonitor -conf ./config.yaml -listen.addr :9108 -pprof.addr "" -logtostderr=true -v=2
```

Endpoints:

- Metrics: `http://localhost:3002/metrics`
- Health: `http://localhost:3002/health`
- pprof: `http://localhost:6062/debug/pprof/`

`-listen.addr` controls the metrics/health HTTP bind address. For example,
use `-listen.addr :9108` to expose metrics on port `9108`.
Set `-pprof.addr ""` to disable pprof.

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

Prometheus may render large numeric values in scientific notation, such as
`3.296e+06`. That value is valid Prometheus text format and equals `3,296,000`.
For `ugnot` gas fee display in GNOT, use:

```promql
gno_node_gas_fee_amount{denom="ugnot"} / 1000000
```

## Prometheus

```yaml
scrape_configs:
  - job_name: "gno-nodes"
    static_configs:
      - targets: ["localhost:3002"]
    scrape_interval: 15s
    metrics_path: /metrics
```

## Grafana

Grafana files live under `grafana/`:

- `grafana/dashboards/gnomonitor.json`: importable dashboard JSON.
- `grafana/provisioning/datasources/prometheus.yaml`: Prometheus datasource provision.
- `grafana/provisioning/dashboards/gnomonitor.yaml`: dashboard provision.
- `grafana/img/grafana.png`: dashboard screenshot.

The dashboard focuses on live operator views: node status, RPC health and
latency, validator signing, and latest block gas. RPC request-rate and endpoint
status table panels are intentionally omitted to keep the dashboard compact;
use the alert expressions below for request failure monitoring.

![gnomonitor Grafana dashboard](grafana/img/grafana.png)

Manual import:

1. Open Grafana.
2. Go to Dashboards > New > Import.
3. Upload `grafana/dashboards/gnomonitor.json`.
4. Select your Prometheus datasource.

Provisioning mount example:

```yaml
volumes:
  - ./grafana/provisioning:/etc/grafana/provisioning
  - ./grafana/dashboards:/var/lib/grafana/dashboards/gnomonitor
```

The provided datasource uses `http://prometheus:9090`. Change it in
`grafana/provisioning/datasources/prometheus.yaml` if your Prometheus server
uses a different URL.

## Recommended Alert Thresholds

Tune these thresholds to your chain block time and validator policy. The values
below are conservative starting points for real-time monitoring.

| Alert | PromQL | Warning | Critical |
| --- | --- | --- | --- |
| Endpoint down | `min_over_time(gno_node_health_status[2m]) == 0` | 2m | 5m |
| Node catching up | `max_over_time(gno_node_catching_up[5m]) == 1` | 5m | 10m |
| Block delay high | `gno_node_block_delay_seconds` | `> 30s` for 5m | `> 60s` for 5m |
| RPC error ratio high | `sum by (chain_name,hostname) (rate(gno_node_rpc_requests_total{result="fail"}[5m])) / sum by (chain_name,hostname) (rate(gno_node_rpc_requests_total[5m]))` | `> 5%` for 5m | `> 20%` for 5m |
| Block results unavailable | `min_over_time(gno_node_block_results_available[5m]) == 0` | 5m | 15m |
| Validator not in set | `gno_validator_in_set == 0` | 5m | 15m |
| Validator signing uptime low | `gno_validator_signing_uptime_ratio` | `< 0.95` for 10m | `< 0.90` for 10m |
| Validator has not signed recently | `time() - gno_validator_last_signed_timestamp_seconds` | `> 120s` | `> 300s` |

Notes:

- Use `gno_validator_in_set` only for validators that are expected to be active
  in the current validator set.
- `gno_validator_signing_uptime_ratio` is based on the in-memory signing window,
  so it starts empty after process restart.
- `gno_node_gas_wanted`, `gno_node_gas_used`, and `gno_node_gas_fee_amount` are
  better used for capacity and fee visibility than paging alerts. Alert on them
  only after you know the normal range for your chain.
