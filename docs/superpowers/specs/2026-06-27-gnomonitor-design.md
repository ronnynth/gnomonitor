# gnomonitor Design

Date: 2026-06-27

## Goal

Build `gnomonitor`, a lightweight real-time Prometheus exporter for Gno/TM2 RPC nodes. The first version focuses on live node health, latest block status, latest-block gas metrics, and current validator block-signing status.

The monitor does not persist data, does not replay historical chain data, and does not run a full transaction indexer. Any windowed metric is an in-memory view of blocks observed by the current process.

## References

- `refer/storymonitor`: project skeleton, scheduler, checker pattern, Prometheus exporter, config style.
- `refer/tx-indexer`: Gno/TM2 HTTP RPC client patterns, block and block result fetching, gas fee decoding from `std.Tx`.
- `https://rpc.test13.testnets.gno.land`: test RPC endpoint.
- `https://github.com/gnoverse/awesome-gno#tools`: ecosystem tools reference.

## Scope

In scope:

- Copy the `storymonitor` skeleton into `/Users/conan/blocknth/aiops/gnomonitor` and adapt it into a Gno-only monitor.
- Expose `/metrics`, `/health`, and pprof endpoints.
- Support multiple Gno RPC targets from YAML config.
- Poll Gno/TM2 HTTP RPC endpoints on a fixed interval.
- Export real-time node health, latest block, peer, validator, gas, and block-signing metrics.
- Support multiple configured validator addresses per target.
- Optionally auto-discover an additional validator address from `/status.validator_info.address`.

Out of scope:

- Persistent storage.
- Historical backfill or replay.
- A full tx-indexer or query API.
- Realm/package/event analytics.
- EVM or generic CometBFT support.

## Architecture

`gnomonitor` will keep the `storymonitor` shape but become Gno-specific:

- `main.go` loads YAML config, starts the HTTP server, starts pprof, and handles graceful shutdown.
- `conf` defines Gno target config only.
- `sched` creates one `GnoChecker` per configured target and manages goroutine lifecycle.
- `gno` contains Gno/TM2 RPC polling, response parsing, gas aggregation, and signing-window logic.
- `base` contains Prometheus metric definitions and common helper methods for health, response time, and request counters.

Each checker polls the configured RPC with HTTP requests. WebSocket subscription is intentionally left out of v1 to keep behavior predictable and compatible with the test RPC.

## Configuration

Example:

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
    validator_addresses:
      - "g1..."
      - "g1..."
```

Rules:

- `http_url`, `hostname`, and `chain_name` are required.
- `check_second` defaults to 5 when unset or invalid.
- `signing_window` defaults to 50 when unset or invalid.
- `validator_addresses` can contain multiple addresses.
- `auto_discover_validator` adds `/status.validator_info.address` when present.
- Validator addresses are deduplicated after merging configured and discovered values.

## Polling Flow

For each polling interval, a checker collects:

1. `/status`
   - Chain ID, node version, latest height, latest block time, catching-up flag, optional validator address.
2. `/net_info`
   - Peer count.
3. `/validators`
   - Validator count, total voting power, and whether monitored validators are currently in set.
4. `/block`
   - Latest block height, time, tx count, total tx count, proposer address, and encoded transactions for gas fee aggregation.
5. `/commit`
   - Latest block precommits for validator signing status.
6. `/block_results?height=<latest>`
   - Only when the latest block has transactions; used for gas wanted and gas used.

The checker only advances signing windows when it observes a new block height. If the height is unchanged, metrics are refreshed where useful but the signing window is not appended.

## Metrics

Common labels:

- `chain_name`
- `hostname`
- `chain_id`
- `node_version`

Validator metrics add:

- `validator_address`

Endpoint metrics may add:

- `endpoint_type`
- `result`

### Node Health

- `gno_node_health_status{endpoint_type}`: endpoint health, `1` for healthy and `0` for unhealthy.
- `gno_node_endpoint_response_time_milliseconds{endpoint_type}`: latest endpoint response time.
- `gno_node_endpoint_response_time_histogram_milliseconds{endpoint_type}`: endpoint response time histogram.
- `gno_node_rpc_requests_total{endpoint_type,result}`: RPC request counter by endpoint and result.
- `gno_node_latest_block_height`: latest consensus block height.
- `gno_node_latest_block_timestamp_seconds`: latest block timestamp.
- `gno_node_block_delay_seconds`: wall-clock delay from latest block time to collection time.
- `gno_node_catching_up`: `/status.sync_info.catching_up`, `1` when true.
- `gno_node_peer_count`: `/net_info.n_peers`.
- `gno_node_validator_count`: number of validators from `/validators`.
- `gno_node_total_voting_power`: sum of voting power from `/validators`.

### Latest Block Gas

- `gno_node_block_txs`: latest block transaction count.
- `gno_node_total_txs`: chain cumulative transaction count from the latest block header.
- `gno_node_gas_wanted`: sum of latest block deliver-tx gas wanted.
- `gno_node_gas_used`: sum of latest block deliver-tx gas used.
- `gno_node_gas_fee_amount{denom}`: sum of gas fee amount by denom from latest block transactions.
- `gno_node_block_results_available`: `1` when latest block results are available, otherwise `0`.

Gas metrics represent the latest observed block only. When block results are unavailable, `gno_node_block_results_available` becomes `0`; gas wanted and gas used keep their last valid values instead of being overwritten with a false zero.

### Validator Block Signing

- `gno_validator_in_set{validator_address}`: whether the validator is currently in the validator set.
- `gno_validator_signing_window_count{validator_address,status}`: count of window entries by `signed`, `missed`, `proposed`, or `not_in_set`.
- `gno_validator_signing_uptime_ratio{validator_address}`: `(signed + proposed) / (signed + proposed + missed)`. `not_in_set` does not enter the denominator.
- `gno_validator_last_signed_timestamp_seconds{validator_address}`: latest observed signing time.
- `gno_validator_last_proposed_timestamp_seconds{validator_address}`: latest observed proposal time.
- `gno_validator_signing_window_slot{validator_address,offset,status}`: current in-memory slot state for a block-signing grid. `offset=0` is the latest observed block. Only one status per offset is `1`.

The signing window is current process state only. It starts empty on process start and grows as new blocks are observed, up to `signing_window`.

## Signing Status Rules

For each monitored validator and newly observed block:

- `not_in_set`: validator is not present in `/validators` for the current polling round.
- `proposed`: latest block proposer address equals the validator address. Proposed blocks are shown separately in slot and count metrics, and count as successful signing for uptime.
- `signed`: validator has a precommit for the latest block.
- `missed`: validator is in set but has no precommit for the latest block.

For slot visualization, precedence is:

1. `not_in_set`
2. `proposed`
3. `signed`
4. `missed`

This lets a proposed block appear distinctly in the grid while aggregate uptime remains based on actual signing.

## Error Handling

Each endpoint failure is isolated:

- Mark the endpoint health as unhealthy.
- Increment the failed request counter.
- Keep the checker running.
- Continue collecting other endpoints where possible.

Known behavior from the test RPC: latest-height `/block_results` can return an internal error such as results not found. This must not fail the whole polling cycle. It only sets `gno_node_block_results_available` to `0`.

When `/status` fails, chain metadata and latest height may be stale until the next successful round. When `/commit` or `/validators` fails, signing-window advancement is skipped for that round to avoid recording false misses.

## Testing

Unit tests:

- Validator address merge and deduplication.
- Signing-window append, trimming, counts, uptime ratio, and slot export.
- Signing status classification for signed, missed, proposed, and not-in-set.
- Gas fee aggregation from current block transactions.
- Block results unavailable behavior.

RPC parsing tests:

- Fixed JSON fixtures for `/status`, `/net_info`, `/validators`, `/block`, `/commit`, and `/block_results`.
- Numeric parsing for string-encoded heights, counts, voting power, gas values, and timestamps.

Integration smoke test:

- Run against `https://rpc.test13.testnets.gno.land`.
- Confirm the process starts and `/metrics` contains core node metrics.
- Do not require `block_results` to be available on every latest block.

## Delivery

The implementation will produce:

- A Gno-only Go project under `/Users/conan/blocknth/aiops/gnomonitor`.
- `config.yaml.example` using the test13 RPC.
- `README.md` with configuration, running instructions, Prometheus scrape example, and metric descriptions.
- Focused tests for parsing, gas aggregation, and signing-window behavior.

Grafana dashboard work is optional for v1. The required deliverable is a complete metrics exporter.
