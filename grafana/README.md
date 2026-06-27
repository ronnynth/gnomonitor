# gnomonitor Grafana

This directory contains a Grafana dashboard and provisioning files for the
Prometheus metrics exported by `gnomonitor`.

## Files

- `dashboards/gnomonitor.json`: importable dashboard JSON.
- `provisioning/datasources/prometheus.yaml`: Prometheus datasource provision.
- `provisioning/dashboards/gnomonitor.yaml`: dashboard provision.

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
