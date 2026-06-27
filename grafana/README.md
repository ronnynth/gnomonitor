# gnomonitor Grafana

This directory contains a Grafana dashboard and provisioning files for the
Prometheus metrics exported by `gnomonitor`.

## Files

- `dashboards/gnomonitor.json`: importable dashboard JSON.
- `provisioning/datasources/prometheus.yaml`: Prometheus datasource provision.
- `provisioning/dashboards/gnomonitor.yaml`: dashboard provision.

The dashboard focuses on live operator views: node status, RPC health and
latency, validator signing, and latest block gas. RPC request-rate and endpoint
status table panels are intentionally omitted to keep the dashboard compact;
use the alert expressions below for request failure monitoring.

## Manual Import

1. Open Grafana.
2. Go to Dashboards > New > Import.
3. Upload `grafana/dashboards/gnomonitor.json`.
4. Select your Prometheus datasource.

## Provisioning

Mount the files into Grafana:

```yaml
volumes:
  - ./grafana/provisioning:/etc/grafana/provisioning
  - ./grafana/dashboards:/var/lib/grafana/dashboards/gnomonitor
```

The provided datasource uses `http://prometheus:9090`. Change it if your
Prometheus server uses a different URL.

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
- `gno_node_gas_fee_amount{denom="ugnot"} / 1000000` displays fees in GNOT.
