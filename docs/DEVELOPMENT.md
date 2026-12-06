# Development notes

## Building locally

```bash
git clone https://github.com/ProphetSe7en/vpn-gateway.git
cd vpn-gateway
docker build -t vpn-gateway:dev .
```

The image is hotio's `base:alpinevpn` (pinned by digest in the `Dockerfile`) with the bandwidth service and the web UI added. The web UI is a Go program in `ui/`; the page itself is embedded in the binary at build time.

## How the parts fit together

```
traffic.conf --> svc-traffic (s6 service)
                   |-- nft-apply (adds, replaces and removes the nft rules)
                   |-- crond (schedule changes, plus a check every 60 s)
                   `-- config watcher (checks the file every 10 s, reloads on change)

svc-webui (s6 service, port 6050), main routes:
  |-- GET  /api/status         current rates and the active schedule rule
  |-- GET  /api/config         full config (passwords and keys masked)
  |-- PUT  /api/config         save config (writes the JSON and traffic.conf)
  |-- GET  /api/stats/stream   live traffic (server-sent events, every 3 s)
  |-- GET  /api/stats/latest   current snapshot
  |-- GET  /api/stats/history  recent history (1h, 6h, 24h, 72h)
  |-- GET  /api/stats/daily    daily volumes (365 days)
  |-- POST /api/stats/reset    clear all statistics
  |-- GET  /api/stats/widget   Homepage widget (public)
  `-- GET  /api/health         healthcheck (public)
```

The limit rules go into hotio's own `inet hotio` table: the upload limit in the output chain before hotio's wg0 accept rule, the download limit in the input chain before hotio's wg0 established-traffic rule.

Measured throughput is the wg0 byte counter minus the bytes the limit rules dropped, since wg0 counts packets before the drop.

## Tests

```bash
cd ui
go test -race ./...
```

CI runs the tests with the race detector and `govulncheck` on every push and pull request.
