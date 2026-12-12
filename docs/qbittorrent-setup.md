# Routing qBittorrent through vpn-gateway

This is the main use case: run one or more qBittorrent containers through the gateway, so all torrent traffic goes through the VPN while the qBittorrent web UI stays reachable on your own network.

## How it works

A qBittorrent container set to use `container:vpn-gateway` as its network shares the gateway's network. It has no network of its own, so all its traffic, the web UI included, goes through the gateway. That means:

- **Port mappings on the qBittorrent container do nothing.** Leave them out.
- **Ports are mapped on the vpn-gateway container.** That is where you open qBittorrent's web UI.
- **The web UI port number has to match** in three places on vpn-gateway and one on qBittorrent.

## Setup guide (AirVPN example)

This example uses [AirVPN](https://airvpn.org/?referred_by=83701) *(referral link: if you sign up through it, the project gets a commission, at no extra cost to you)* with WireGuard and hotio's qBittorrent image on Unraid. We use AirVPN because it forwards several ports to the same address, which you need to [run several qBittorrent instances](#several-qbittorrent-instances). Any provider with a WireGuard config works the same way for a single instance.

The example uses two port numbers:

- **7075** is qBittorrent's web UI. Any free port works, as long as you use the same number everywhere below.
- **55000** is the forwarded port that other peers connect to. With AirVPN you pick it yourself.

### Step 1: Get the WireGuard config and a forwarded port from AirVPN

1. In the AirVPN Client Area, open **Config Generator**, choose **WireGuard** and a server, and download the config.
2. Save it as `wg0.conf` in vpn-gateway's `/config/wireguard/` folder.
3. In the Client Area, open **Forwarded ports** and add a port, for example 55000. If another customer already has that number, pick a different one.

AirVPN can also send the forwarded port on to a different local port. Leave that out, so the forwarded port and the port qBittorrent listens on are the same number. qBittorrent tells other peers the port it listens on, so if the two differ, nobody can connect to you.

### Step 2: Add port mappings on vpn-gateway

You reach qBittorrent's web UI through the vpn-gateway container, not through qBittorrent itself. Add a port mapping for each qBittorrent instance, next to the one for vpn-gateway's own web UI.

![vpn-gateway port mappings](images/vpn-gateway-ports.png)

| Port mapping | Purpose |
|--------------|---------|
| `6050:6050` | vpn-gateway web UI |
| `7075:7075` | qBittorrent web UI |

The `WebUI` field at the top of the template, `http://[IP]:[PORT:6050]`, is vpn-gateway's own web UI, not qBittorrent's.

### Step 3: Set the vpn-gateway variables

Two variables connect qBittorrent to the gateway (marked in red):

![vpn-gateway variables](images/vpn-gateway-variables.png)

| Variable | Value | Purpose |
|----------|-------|---------|
| `VPN_EXPOSE_PORTS_ON_LAN` | `7075/tcp,6050/tcp` | Opens these ports through the VPN firewall so you can reach them from your own network. **Must include** qBittorrent's web UI port (7075) and vpn-gateway's web UI port (6050). |
| `VPN_PORT_REDIRECTS` | `55000@55000/tcp` | Sends the port forwarded by AirVPN on to qBittorrent. The number before `@` is the forwarded port, the number after `@` is the port qBittorrent listens on for other peers. Keep them the same. |

The other VPN variables (`VPN_ENABLED`, `VPN_CONF`, `VPN_PROVIDER` and so on) set up the VPN connection itself, see [hotio's documentation](https://hotio.dev/containers/base/). For AirVPN, use `VPN_PROVIDER=generic` with the config from step 1.

### Step 4: Remove the port mapping and turn off the VPN on qBittorrent

Since qBittorrent shares vpn-gateway's network, change these on the qBittorrent container:

1. **Remove the host port mapping.** It does nothing on a shared network and can cause conflicts.
2. **Set `VPN_ENABLED=false`.** vpn-gateway handles the VPN. With the VPN turned on in both, qBittorrent does not start. The other VPN variables can stay or go.
3. **Clean up Extra Parameters.** Remove `--hostname` and `--cap-add=NET_ADMIN` if they are there. qBittorrent gets its hostname from vpn-gateway, and setting one stops it from starting. `NET_ADMIN` is only needed on vpn-gateway.

![Remove qBittorrent host port](images/qbit-remove-port.png)

### Step 5: Set qBittorrent's network and web UI port

Set qBittorrent to use vpn-gateway's network, and add the `WEBUI_PORTS` variable with the same port number:

![qBittorrent network and WEBUI_PORTS](images/qbit-add-settings.png)

| Setting | Value | Why |
|---------|-------|-----|
| `WebUI` | `http://192.168.0.5:7075` | The vpn-gateway host and port. This is how you open qBittorrent's web UI. |
| `Network Type` | `Container` | Share vpn-gateway's network. |
| `Container Network` | `vpn-gateway` | Pick your vpn-gateway container. |
| `WEBUI_PORTS` | `7075/tcp` | The port qBittorrent listens on inside the shared network. **Must match** the port mapped on vpn-gateway. Use hotio's format: the number plus `/tcp`. |

### Step 6: Set qBittorrent's incoming port

In qBittorrent's web UI, open **Settings > Connection** and set **Port used for incoming connections** to the forwarded port, 55000 in this example. It has to match the port in your AirVPN account and the number after `@` in `VPN_PORT_REDIRECTS`.

### Where each port number goes

The web UI port (7075) appears in four places:

| Where | Setting | Value |
|-------|---------|-------|
| vpn-gateway | Port mapping (host) | `7075` |
| vpn-gateway | Port mapping (container) | `7075` |
| vpn-gateway | `VPN_EXPOSE_PORTS_ON_LAN` | `7075/tcp` |
| qBittorrent | `WEBUI_PORTS` | `7075/tcp` |

The forwarded port (55000) appears in three:

| Where | Setting | Value |
|-------|---------|-------|
| AirVPN | Forwarded ports | `55000` |
| vpn-gateway | `VPN_PORT_REDIRECTS` | `55000@55000/tcp` |
| qBittorrent | Port used for incoming connections | `55000` |

## Docker Compose example

vpn-gateway with an AirVPN WireGuard config and one qBittorrent instance:

```yaml
services:
  vpn-gateway:
    image: ghcr.io/prophetse7en/vpn-gateway:v1.4.12
    container_name: vpn-gateway
    cap_add:
      - NET_ADMIN
    sysctls:
      - net.ipv6.conf.all.disable_ipv6=1
    ports:
      - "6050:6050"   # vpn-gateway web UI
      - "7075:7075"   # qBittorrent web UI
    environment:
      - VPN_ENABLED=true
      - VPN_CONF=wg0
      - VPN_PROVIDER=generic
      - VPN_LAN_NETWORK=192.168.0.0/24
      - VPN_EXPOSE_PORTS_ON_LAN=7075/tcp,6050/tcp
      - VPN_PORT_REDIRECTS=55000@55000/tcp
      - VPN_HEALTHCHECK_ENABLED=true
      - PUID=99
      - PGID=100
      - UMASK=002
      - TZ=Europe/Oslo
    volumes:
      - /path/to/vpn-gateway/config:/config

  qbittorrent:
    image: ghcr.io/hotio/qbittorrent:latest
    container_name: qbittorrent
    network_mode: "container:vpn-gateway"
    depends_on:
      vpn-gateway:
        condition: service_healthy
    # No ports: they are mapped on vpn-gateway.
    # No VPN settings: the gateway handles the VPN.
    environment:
      - VPN_ENABLED=false
      - WEBUI_PORTS=7075/tcp
      - PUID=99
      - PGID=100
      - UMASK=002
      - TZ=Europe/Oslo
    volumes:
      - /path/to/qbittorrent/config:/config
      - /path/to/data:/data
```

The qBittorrent part is short on purpose: `network_mode`, `VPN_ENABLED=false`, `WEBUI_PORTS` and your usual paths. vpn-gateway handles the VPN and the ports.

## Several qBittorrent instances

All instances share one network, so each needs its **own web UI port** and its **own forwarded port**:

| Instance | `WEBUI_PORTS` | Port mapping on vpn-gateway | Forwarded port |
|----------|---------------|-----------------------------|----------------|
| qbit-movies | `7074/tcp` | `7074:7074` | 55001 |
| qbit-tv | `7075/tcp` | `7075:7075` | 55002 |
| qbit-misc | `7076/tcp` | `7076:7076` | 55003 |

All web UI ports go in `VPN_EXPOSE_PORTS_ON_LAN`, and all forwarded ports in `VPN_PORT_REDIRECTS`, separated by commas:

```
VPN_EXPOSE_PORTS_ON_LAN=7074/tcp,7075/tcp,7076/tcp,6050/tcp
VPN_PORT_REDIRECTS=55001@55001/tcp,55002@55002/tcp,55003@55003/tcp
```

Then set each instance's incoming port (step 6) to its own forwarded port.

This needs a provider that forwards several ports to the same address. AirVPN forwards up to 5 per account. PIA and Proton give one port per connection, see [Running several qBittorrent instances](../README.md#running-several-qbittorrent-instances) in the README.

## Troubleshooting

**qBittorrent's web UI cannot be reached:**
- The port must be in all three places on vpn-gateway: the port mapping, `VPN_EXPOSE_PORTS_ON_LAN` and the container port.
- `WEBUI_PORTS` on qBittorrent must match that port.
- Check the log with `docker logs vpn-gateway`.

**qBittorrent does not start:**
- Remove all port mappings from the qBittorrent container. They conflict with the shared network.
- Remove `--hostname` and `--cap-add=NET_ADMIN` from Extra Parameters.
- Set `VPN_ENABLED=false` on qBittorrent, or remove its VPN variables. The gateway handles the VPN.

**Two instances conflict:**
- Each qBittorrent instance needs its own `WEBUI_PORTS` value, since two containers on the same network cannot listen on the same port.

**qBittorrent shows "firewalled" or gets no incoming connections:**
- `VPN_PORT_REDIRECTS` has the format `forwarded_port@qbittorrent_port/tcp`, and both numbers should be the same.
- qBittorrent's port for incoming connections must match that number.
- The port must be active in your AirVPN account, without a different local port.

**qBittorrent loses its connection after vpn-gateway is updated or recreated:**

Docker gives vpn-gateway a new container ID every time it is recreated. Containers set to use its network keep pointing at the old one and lose their connection, and Docker does not reconnect them by itself.

This is also why the README recommends a pinned version tag: update vpn-gateway when you are ready to deal with the containers that depend on it.

On **Unraid**, restarting qBittorrent is usually not enough. Two ways to fix it:

- **[containernetwork-autofix](https://github.com/ProphetSe7en/containernetwork-autofix)** (recommended) notices when vpn-gateway is recreated and recreates the containers that depend on it.
- **By hand:** edit each qBittorrent container in the Unraid UI and click **Apply** without changes. Unraid then recreates it with a fresh connection to the gateway.

With **Docker Compose**, `depends_on` with `condition: service_healthy` (as in the example above) makes qBittorrent wait until vpn-gateway is healthy before it starts.
