# Getting help

## Discord (questions and setup help)

Join the [TRaSH-Guides Discord](https://trash-guides.info/discord) and go to **[#prophetse7en-apps](https://discord.com/channels/492590071455940612/1486391669384417300)** under Community Apps. This is the best place for:

- Questions about setting up the VPN, port forwarding or routing qBittorrent through the gateway
- Help with the bandwidth limits and the schedule
- Ideas and suggestions

## GitHub issues (bugs)

[Open a bug report](https://github.com/prophetse7en/vpn-gateway/issues/new/choose) if you hit a problem you can reproduce. Please include:

- The vpn-gateway version (shown in the web UI)
- Your VPN provider, and which apps you route through the gateway
- The steps that lead to the problem
- The relevant lines from `docker logs vpn-gateway`, with WireGuard keys, passwords and your public IP address removed

## Security problems

Please do not open a public issue. See [SECURITY.md](../SECURITY.md) for how to report them privately.

## Documentation

- [README](../README.md): install, configuration and troubleshooting
- [qBittorrent setup guide](../docs/qbittorrent-setup.md)
- [Authentication and security](../docs/AUTHENTICATION.md)
- [CHANGELOG](../CHANGELOG.md): what changed in each release
- [hotio's base image](https://hotio.dev/containers/base/): the VPN variables and provider setup
