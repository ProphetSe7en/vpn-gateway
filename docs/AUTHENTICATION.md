# Authentication and security

vpn-gateway asks for a login before you can reach the web UI. The settings work the same way as the Security panel in Radarr and Sonarr, and live under **Settings > Security**.

## First run

1. Open `http://your-host:6050`. The first visit takes you to `/setup`.
2. Create an admin username and password. The password needs at least 10 characters with at least two of: upper case, lower case, digits, symbols. A passphrase of 16 characters or more needs no mix. The maximum is 72 bytes, which is 72 characters if you only use English letters, digits and symbols.
3. You are logged in and land in the web UI.

Passwords are stored as a bcrypt hash (cost 12) in `/config/auth.json`. Sessions are saved in `/config/sessions.json`, so a container restart does not log you out.

## Login settings

**Authentication** decides how you log in:

- **Forms (login page)**, the default: a login page and a session cookie that lasts 30 days by default (**Session TTL** under Settings > Security).
- **Basic:** the browser's own password prompt. Use this only when a reverse proxy in front of vpn-gateway already handles the login.
- **None:** no login at all. You have to confirm with your password to turn this on, because anyone who can reach the port then has full control: they can change the limits, turn them off and read the stored service passwords. Only use it on a host nothing else can reach.

**Authentication Required** decides who has to log in:

- **Disabled for Trusted Networks**, the default: devices on the trusted list skip the login.
- **Enabled:** every request needs a login, also from your own network.

## Protection against password guessing

Every place that accepts the password allows 5 attempts per minute from the same address: the login page, the setup page, changing the password, the Basic password prompt, and the password confirmation for turning authentication off. After that, the gateway answers "Too many attempts" until the minute has passed.

With **Basic**, only wrong passwords count, so a logged-in browser is never slowed down. After changing the password with Basic, close the gateway's open tabs first. A tab that still sends the old password uses up the attempts, and the browser shows "Too many attempts" instead of a new login prompt until the minute has passed.

Each failed attempt writes one line to the container log:

```
auth: login_failed ip=203.0.113.7 username="admin" reason=bad_credentials user_agent="..."
```

The format stays the same between releases, so it works with fail2ban. Behind a reverse proxy, add the proxy under **Trusted Proxies** so the limit and the log use each visitor's own address instead of the proxy's.

## Trusted networks

By default, every private address range counts as trusted: the usual home network ranges, link-local and loopback, the same list Radarr and Sonarr use. **Anything on this list gets full access without a password.** That includes every other container on your Docker host and every device on your home Wi-Fi.

To narrow it, list specific addresses or ranges under **Settings > Security**, for example:

- `192.168.0.0/24` for the whole home network
- `10.0.0.0/24` for a WireGuard tunnel into your network
- `192.168.0.5/32` for one device

Loopback (`127.x`) is always trusted so the Docker healthcheck works whatever the list says.

To lock the list from the container side, set the `TRUSTED_NETWORKS` variable in the Unraid template or your `docker-compose.yml`, in the same format. The field in Settings is then read-only, and the list can only be changed by editing the template and restarting. Someone who gets into the web UI cannot widen it.

## API key

Every install has an API key, shown under **Settings > Security**, where you can also make a new one. Send it with requests as a header:

```
X-Api-Key: <your-key>
```

It also works as `?apikey=<your-key>` in the address, but the key then ends up in access logs and browser history, so prefer the header.

Use the key for scripts, Uptime Kuma and other tools that call `/api/*`. Two endpoints need no key:

- `/api/health` answers `{"ok":true}`, for the Docker healthcheck, Uptime Kuma and reverse proxy health checks.
- `/api/stats/widget` gives the formatted totals for the [Homepage widget](homepage-widget.md). It shows no settings or passwords.

## Behind a reverse proxy

For SWAG, Authelia, Traefik, Caddy or another proxy that handles HTTPS:

1. Add the proxy's address under **Trusted Proxies**, or lock it with the `TRUSTED_PROXIES` variable (same format as `TRUSTED_NETWORKS`).
2. Make sure the proxy sends `X-Forwarded-For` and `X-Forwarded-Proto: https`.
3. Choose **Forms** if vpn-gateway should show its own login, or **Basic** if the proxy handles the login.

vpn-gateway only trusts the `X-Forwarded-*` headers when the request comes straight from a trusted proxy. Other containers on the same Docker network cannot fake their address that way.

## Lost password

There is no email reset. To start over:

1. Stop the container.
2. Delete `/config/auth.json`. It holds the login and the API key. Your limits, schedule and traffic statistics are in other files and are not touched.
3. Start the container.
4. Open the web UI. You are taken to `/setup` to create a new login. You also get a new API key, so update scripts and tools that use the old one.

Anyone who can delete that file can also take over vpn-gateway, so protect `/config` the same way you protect your WireGuard config.
