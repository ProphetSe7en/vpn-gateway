# Homepage widget

vpn-gateway has a built-in endpoint for [Homepage](https://gethomepage.dev/) dashboards. It needs no API key. Add this to your `services.yaml`:

```yaml
- VPN Gateway:
    icon: https://raw.githubusercontent.com/prophetse7en/vpn-gateway/main/icon.png
    href: http://YOUR_IP:6050
    widget:
        type: customapi
        url: http://vpn-gateway:6050/api/stats/widget
        refreshInterval: 10000
        display: block
        mappings:
          - field: dlSpeed
            label: DL Speed
          - field: ulSpeed
            label: UL Speed
          - field: totalDl
            label: Total DL
          - field: totalUl
            label: Total UL
```

Replace `YOUR_IP` with your server's address. In the widget `url`, replace `vpn-gateway` with the container's hostname, or with its IP address if Homepage runs on a different Docker network.

## Available fields

| Field | Example | Description |
|-------|---------|-------------|
| `dlSpeed` | `45.2 MB/s` | Current download speed |
| `ulSpeed` | `12.8 MB/s` | Current upload speed |
| `totalDl` | `2.35 TB` | Total downloaded since the statistics were last reset |
| `totalUl` | `8.71 TB` | Total uploaded |
| `dailyDl` | `124.5 GB` | Downloaded in the last 24 hours |
| `dailyUl` | `48.3 GB` | Uploaded in the last 24 hours |

The values come ready formatted, so Homepage needs no `scale`, `suffix` or `format`. Add or remove entries under `mappings` to choose which fields to show.
