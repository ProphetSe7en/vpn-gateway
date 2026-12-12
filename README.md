# vpn-gateway

![GitHub Release](https://img.shields.io/github/v/release/ProphetSe7en/vpn-gateway?label=latest) ![GitHub last commit](https://img.shields.io/github/last-commit/ProphetSe7en/vpn-gateway/main?label=last%20commit)

A WireGuard VPN container for qBittorrent and other apps, with bandwidth limits, a schedule and traffic statistics in a web UI.

vpn-gateway is [hotio's VPN base image](https://hotio.dev/containers/base/) with a bandwidth layer on top. Route one or more containers through it, set how fast the tunnel may download and upload, and change the limits by time of day. Everything hotio's image does (WireGuard, port forwarding, DNS leak protection, the PIA and Proton integrations) works the same way.

## Features

- **Bandwidth limits:** separate download and upload limits for everything that goes through the tunnel, set in MB/s.
- **Schedule:** different limits by time of day and day of the week. A rule stays active until the next one takes over, also across midnight.
- **Web UI:** set limits, schedule and service monitoring from the browser on port 6050. You can also edit `traffic.conf` by hand; changes apply within 10 seconds without a restart.
- **Traffic statistics:** a live throughput graph, 72 hours of history and 365 days of daily volumes. The statistics survive container restarts.
- **Per-app traffic:** download and upload for qBittorrent, download for SABnzbd, and live channels and viewers for Dispatcharr.
- **Recovers after a VPN reconnect:** when the tunnel reconnects and hotio rebuilds its firewall, vpn-gateway puts the limits back within a minute.
- **Login and API key:** a login page, trusted networks, protection against password guessing and an API key for scripts. See [Authentication and security](docs/AUTHENTICATION.md).
- **Homepage widget:** download and upload speed and totals for [Homepage](https://gethomepage.dev/) dashboards. See [Homepage widget](docs/homepage-widget.md).

## Quick start

> **Use a version tag, not `latest`.** Every container routed through vpn-gateway loses its connection if an update breaks the gateway, and stays offline until it is fixed or rolled back. Use a version tag and update when you are ready.

**Current version: `v1.4.12`** ([all tags](https://github.com/prophetse7en/vpn-gateway/pkgs/container/vpn-gateway))

### Unraid

Search for **vpn gateway** (without the hyphen) in the Apps tab and click Install. Fill in the VPN settings and put your WireGuard config in `/config/wireguard/wg0.conf` if your provider has no built-in support.

To update, change the version tag in the Repository field and click **Apply**.

### Docker

```bash
docker run -d \
  --name vpn-gateway \
  --cap-add=NET_ADMIN \
  --sysctl net.ipv6.conf.all.disable_ipv6=1 \
  -v /path/to/config:/config \
  -p 6050:6050 \
  -e VPN_ENABLED=true \
  -e VPN_CONF=wg0 \
  -e VPN_PROVIDER=generic \
  -e VPN_LAN_NETWORK=192.168.1.0/24 \
  -e VPN_EXPOSE_PORTS_ON_LAN=6050/tcp \
  ghcr.io/prophetse7en/vpn-gateway:v1.4.12
```

Set `VPN_LAN_NETWORK` to your home network. A Docker Compose example with qBittorrent is in the [qBittorrent setup guide](docs/qbittorrent-setup.md).

### First run

Open `http://<server-ip>:6050`. The first visit takes you to `/setup`, where you create the admin login. A default `/config/traffic.conf` is created on the first start, with every option explained.

## Configuration

### Volumes and ports

| | |
|---|---|
| `/config` | WireGuard config, `traffic.conf`, login and traffic statistics |
| `6050` | Web UI. Also add `6050/tcp` to `VPN_EXPOSE_PORTS_ON_LAN`, or hotio's firewall blocks it. |

Ports for apps routed through the gateway (for example qBittorrent's web UI) are mapped on vpn-gateway, not on the app. See [Routing qBittorrent through vpn-gateway](#routing-qbittorrent-through-vpn-gateway).

### Environment variables

The VPN itself is set up with hotio's variables (`VPN_ENABLED`, `VPN_CONF`, `VPN_PROVIDER`, `VPN_LAN_NETWORK`, `VPN_EXPOSE_PORTS_ON_LAN`, `VPN_PORT_REDIRECTS` and more). See [hotio's documentation](https://hotio.dev/containers/base/). vpn-gateway adds two:

| Variable | Default | What it does |
|---|---|---|
| `TRUSTED_NETWORKS` | *(empty)* | Lock **Trusted Networks** from the container side. Comma-separated addresses or ranges. When set, the field in Settings cannot be changed from the web UI. |
| `TRUSTED_PROXIES` | *(empty)* | Lock **Trusted Proxies** from the container side. Only needed behind a reverse proxy. |

Both are optional.

### Bandwidth and schedule

Set limits and the schedule in the web UI under **Settings**, or in `/config/traffic.conf`. Changes are picked up within 10 seconds.

```bash
# Values in MB/s. 0 means no limit.
DEFAULT_DOWN=75
DEFAULT_UP=75

SCHEDULE_ENABLED=true

# Weekday nights: full speed
SCHEDULE_1_TIME="23:00"
SCHEDULE_1_DOWN=0
SCHEDULE_1_UP=0
SCHEDULE_1_DAYS="mon-thu"

# Weekday daytime: limited
SCHEDULE_2_TIME="06:00"
SCHEDULE_2_DOWN=75
SCHEDULE_2_UP=75
SCHEDULE_2_DAYS="mon-fri"
```

Each rule means "from this time, use these limits". Days can be a range (`mon-fri`), a list (`mon,wed,fri`) or one day (`tue`). Leave `DAYS` out for every day.

Two more settings:

```bash
# Burst buffer in milliseconds (default 500).
# Higher gives smoother throughput, lower keeps closer to the limit.
BURST_MS=500

# Write limit changes to the container log (default true).
LOG_CHANGES=true
```

When a new version adds options, they are added to your existing `traffic.conf` with your own settings kept. Leave the `CONFIG_VERSION` line as it is.

## How it works

vpn-gateway adds limit rules to the firewall that hotio's image already sets up. Traffic above the limit is dropped, and the downloads and uploads slow down to match. In testing, the real throughput was about 97% of the set limit.

The limit applies to the tunnel as a whole. All containers that share vpn-gateway's network (for example several qBittorrent containers set to `--net=container:vpn-gateway`) share the same limits.

## Web UI

The web UI has three tabs:

- **Traffic:** live throughput, traffic per app, and active Dispatcharr streams.
- **Volume:** how much went through the tunnel, from the last hour up to a year, with running totals per app.
- **Settings:** bandwidth, schedule, service monitoring, security and tools.

Settings saved in the web UI are written to both `/config/.traffic-ui.json` and `/config/traffic.conf`. If you edit `traffic.conf` by hand, the web UI uses whichever file was changed last.

## Traffic statistics

- **VPN total** is everything that goes through the WireGuard tunnel, including the TCP/IP headers.
- **Per-app totals** are what qBittorrent, SABnzbd and Dispatcharr report themselves, so they are always lower than the VPN total.

The statistics are saved to `/config/.traffic-stats.json` every 5 minutes and when the container stops. With a few apps the file stays at about 13 MB.

## Routing qBittorrent through vpn-gateway

Route one or more qBittorrent containers through the gateway so all torrent traffic goes through the VPN, while the qBittorrent web UI stays reachable on your network.

**[Step-by-step setup guide with screenshots](docs/qbittorrent-setup.md)**, covering port mapping, port forwarding, a Docker Compose example and several instances.

### Troubleshooting

**qBittorrent's web UI cannot be reached:**
- The port must be in all three places on vpn-gateway: the port mapping, `VPN_EXPOSE_PORTS_ON_LAN` and the container port.
- `WEBUI_PORTS` on qBittorrent must match that port.
- Check the log with `docker logs vpn-gateway`.

**qBittorrent does not start:**
- Remove all port mappings from the qBittorrent container. They conflict with the shared network.
- Set `VPN_ENABLED=false` on qBittorrent, or remove its VPN variables. The gateway handles the VPN.

**Two instances conflict:**
- Each qBittorrent instance needs its own `WEBUI_PORTS` value, since two containers on the same network cannot listen on the same port.

**Port forwarding does not work:**
- `VPN_PORT_REDIRECTS` has the format `vpn_port@container_port/tcp`.
- qBittorrent's port for incoming connections must match the number after `@`.
- The forwarded port must be active in your VPN provider's account.

### Running several qBittorrent instances

Each qBittorrent instance needs its own forwarded port to accept incoming connections. With one VPN connection, that means the provider must forward several ports to the same address.

- **AirVPN** forwards up to 5 ports per account. You choose the port numbers, and they stay reserved to your account, also when you switch servers.
- **PIA** and **Proton** give one port per connection, picked by the server. Proton's port usually changes when you reconnect.

We run vpn-gateway with [AirVPN](https://airvpn.org/?referred_by=83701) *(referral link: if you sign up through it, the project gets a commission, at no extra cost to you)* for this reason. Any provider with a WireGuard config works for a single instance.

### After vpn-gateway restarts

Docker gives vpn-gateway a new container ID every time it is recreated, for example after an update. Containers set to use its network keep pointing at the old one and lose their connection. On Unraid the fix by hand is to edit each of them and click **Apply** without changes.

[containernetwork-autofix](https://github.com/ProphetSe7en/containernetwork-autofix) does this for you: it notices when vpn-gateway is recreated and recreates the containers that depend on it. Install it alongside vpn-gateway.

## Useful commands

```bash
# Show the active limit rules and their counters
docker exec vpn-gateway nft-apply status

# Remove the limits for testing. The once-a-minute check puts them back,
# so to turn limiting off, use the web UI.
docker exec vpn-gateway nft-apply clear

# Limit changes and schedule changes
docker logs vpn-gateway
```

## Support

- **Discord:** [#prophetse7en-apps](https://discord.com/channels/492590071455940612/1486391669384417300) on the [TRaSH-Guides Discord](https://trash-guides.info/discord), under Community Apps.
- **Bugs and feature requests:** [GitHub issues](https://github.com/prophetse7en/vpn-gateway/issues).
- **Security issues:** see [SECURITY.md](SECURITY.md).

## Acknowledgments

- **[hotio](https://hotio.dev):** the [base image](https://hotio.dev/containers/base/) does all the VPN work: WireGuard, the firewall, DNS leak protection and the provider integrations. vpn-gateway adds the bandwidth layer and the web UI.

## Development

vpn-gateway is developed with active AI assistance (Claude, Anthropic) under human direction. Design decisions, code review, testing on a real Unraid and qBittorrent setup, and releases are done by ProphetSe7en. Issues and pull requests are reviewed by a person. See [Development notes](docs/DEVELOPMENT.md) for building and working on the code.

## Sponsoring

vpn-gateway is free and open source. If you like it and want to support its development, you can sponsor it on [GitHub Sponsors](https://github.com/sponsors/ProphetSe7en) or [Ko-fi](https://ko-fi.com/prophetse7en), once or monthly. Thank you either way.

Links to AirVPN in this README are referral links. A first purchase through them gives the project a commission.

## License

[MIT](LICENSE)
