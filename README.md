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
./gnomonitor -conf ./config.yaml -listen.addr :3002 -pprof.addr localhost:6062 -logtostderr=true -v=5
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

## Prometheus

```yaml
scrape_configs:
  - job_name: "gno-nodes"
    static_configs:
      - targets: ["localhost:3002"]
    scrape_interval: 15s
    metrics_path: /metrics
```
