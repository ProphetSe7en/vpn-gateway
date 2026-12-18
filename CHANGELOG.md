# Changelog

## v1.4.13

Security updates only. Nothing changes in how the gateway works, and there is nothing to migrate.

### Security

- **Updated base image.** The image is built on hotio's latest base, which brings Alpine security fixes for BusyBox and SQLite along with smaller package updates.

## v1.4.12

Turning bandwidth limiting on now works without a restart, and the schedule keeps running after a manual reload. This release also adds links for supporting the project and includes security updates. There is nothing to migrate.

### New: Support the project

vpn-gateway is free and open source. Under the version at the top of the page there is now a **Support project** link. It opens **Settings > Support**, with links to GitHub Sponsors and Ko-fi. Ko-fi works without a GitHub account. There are no banners or reminders, only the link.

### Fixed

- **Turning bandwidth limiting on takes effect right away.** If limiting was off when the gateway started, turning it on in the web interface did nothing until the container was restarted. It now applies within about 10 seconds.
- **The schedule keeps running after a manual reload.** Running `nft-apply reload` by hand stopped the scheduled limit changes and the once-a-minute check until the settings were changed again. The gateway now starts them again within a few seconds.

### Security

- **Built with Go 1.27.5.** The web interface is built with the current Go release, which fixes several issues where a specially crafted request could make the web server use too much memory or CPU. Nothing changes in how the gateway works.

## v1.4.11

vpn-gateway now limits how fast someone can guess the password, and accepts long passphrases. This release also includes security updates. Nothing changes in how the bandwidth limits work, and there is nothing to migrate.

### New: Protection against password guessing

Every place that accepts the password now allows 5 attempts per minute from the same address. After that, the gateway refuses further attempts from that address until the minute has passed. This covers the login page, first-time setup, changing the password, the browser's password prompt when **Authentication** is set to **Basic**, and the password confirmation for turning authentication off.

- **With Basic, only wrong passwords count.** The browser sends the password with every request, so a logged-in browser is never slowed down.
- **Failed attempts are logged** with the address, username and browser, in a fixed format that tools such as fail2ban can read. See [Authentication and security](docs/AUTHENTICATION.md#protection-against-password-guessing).
- **Behind a reverse proxy,** add the proxy under **Trusted Proxies** so each visitor is counted by their own address instead of the proxy's.

**Note:** with **Basic**, a browser tab left open from before a password change keeps sending the old password and can use up the attempts. Close old tabs after changing the password.

### Improved

- **Long passphrases work as passwords.** A password of 16 characters or more no longer needs a mix of upper case, lower case, digits and symbols. Shorter passwords still do. A password longer than 72 bytes now gets a clear message saying so.

### Security

- **The SABnzbd API key no longer shows up in error messages.** When SABnzbd could not be reached, the error from the Test button and in the service details included the full request address, API key included.
- **The image includes Alpine's latest security updates.** The base image is updated, and each build now also installs the latest Alpine package updates. This clears the high-severity openssl vulnerabilities that container scanners reported.

## v1.4.10

### Fixed

- **Scheduled bandwidth limits now always switch as planned.** When a scheduled change and the gateway's own once-a-minute check ran at the same moment, the limit could be applied twice, and later changes could then fail to remove it. A limit could stay in place after its scheduled end, for example a daytime cap that never lifted at night. Changes now run one at a time, a leftover limit is removed automatically within a minute, and a failed removal shows up in the log.
- **Turning the schedule off now leaves no schedule entries behind.** The once-a-minute check keeps running.

## v1.4.9

### Fixed

- **Security patches.** The web interface is built with the current Go release, which adds a block on certificates that are no longer trusted, and the base image brings an updated certificate list plus current Alpine, curl and expat patches. Nothing changes in how the gateway works.

## v1.4.8

### Added

- **Exit IP badge option.** Shows the address the outside world actually sees, measured through the tunnel. On some providers, PIA among them, that is not the same as the VPN server address. Off unless you pick it, because it is the only badge option that sends a request outside your network.
- **A notice when qBittorrent is not using your forwarded port.** For PIA and Proton, where the port can change. It points at the "Auto-sync listening port" setting; nothing in qBittorrent is changed unless you turn that on.

### Changed

- **Dashboard values are green only once checked.** The forwarded port turns green when qBittorrent is confirmed to be on it.
- **Auto-sync now also fixes a port that was changed somewhere else**, not just one the provider rotated.

## v1.4.7

### Fixed

- **Security patches for the web interface.** The web interface is now built with the current Go release, which carries fixes for the template engine that renders the login and setup pages. The cryptography library used for password hashing and sessions was updated as well. Nothing changes in how the gateway works.

## v1.4.6

### Fixed

- **The VPN IP badge is now called "VPN server".** It shows the address your tunnel connects to. With most providers that is also the address websites and trackers see, but some providers, PIA among them, send traffic out through another address. The old label promised more than it could tell you. Settings now points you to where you can check the address the outside world sees. The badge still offers the same choices: VPN server, tunnel address, both, or off.

### Changed

- **Base image updated** with the latest security patches. Nothing changes in how the gateway works.

## v1.4.5

### Fixed

- **qBittorrent 5.2 and newer can log in again.** qBittorrent 5.2 changed how its login works, so vpn-gateway could not sign in when a Username and Password were set. Traffic stats and the automatic port update for PIA and Proton stopped working. Both older and newer qBittorrent versions now work.
- **Correcting a wrong qBittorrent password takes effect right away.** After a few failed logins, vpn-gateway used to wait 15 minutes even once the password was fixed.

### Changed

- **Base image updated** to the latest `ghcr.io/hotio/base:alpinevpn`. This brings s6-overlay 3.2.3.2 plus OpenSSL, curl, and other Alpine security patches. No change to the traffic-shaping engine.
- **Updated for the new s6-overlay service layout**, so all hotio services keep starting as before: the VPN healthcheck, Unbound DNS, PIA and Proton port forwarding, and Privoxy. No configuration change needed.

## v1.4.4

Security and maintenance release.

### Changed

- **Hardened how vpn-gateway reaches your qBittorrent, SABnzbd, and Dispatcharr instances.** Those requests now always go straight to the local service inside the shared VPN network, and can no longer be redirected by a proxy setting in the container's environment. No configuration change needed.
- **Base image updated** to the latest `ghcr.io/hotio/base:alpinevpn` for current Alpine 3.23.5, OpenSSL, and expat security patches. No change to the traffic-shaping engine.

## v1.4.3

Maintenance release.

### Changed

- **TRUSTED_PROXIES accepts CIDR ranges** alongside literal IPs. Same as the other containers — useful when the reverse proxy lives on a Docker bridge with dynamic container IPs.
- **Go toolchain bumped to 1.25.10** for upstream `govulncheck` fixes in the standard library.
- **Base image refreshed** to the latest `ghcr.io/hotio/base:alpinevpn` (s6-overlay execline 2.9.9.0, upstream Alpine + apk metadata updates).

## v1.4.2

Follow-up patch — v1.4.1 tried to fix the masked-credential validation error but left the root cause in place. v1.4.2 closes it properly.

### Fixed

- **"API key must be entered, not the masked placeholder" on Settings saves — for real this time.** v1.4.1 widened the unmask lookup to Port → Name → positional index, on the theory that port numbers didn't round-trip cleanly through the UI. That theory was wrong. The actual cause is a slice-aliasing bug in `handlePutConfig`: the struct copy `cfg = *existing` shares the `Ports` backing array with `existing.Ports`, so `json.Unmarshal` writing the `********` sentinel into `cfg.Ports[i].APIKey` also mutated `existing.Ports[i].APIKey`. The unmask loop then built its lookup map from the mutated `existing.Ports` — reading back `********` instead of the stored key — and the swap was a no-op. Validation rightly rejected the placeholder. Fix: snapshot the stored port credentials before the unmarshal, so the lookup map holds the real values when the merge runs. The three-tier fallback from v1.4.1 is preserved — it's still useful for genuine port-number edits — just fed from the pre-unmarshal snapshot.

### Changed

- **Toast duration bumped** — 3 s was too short to read longer server messages, especially validation errors with field names. Success toasts now linger 6 s, error toasts 9 s. Matches Clonarr's longer-is-better pattern without going all the way to its 8 s default (vpn-gateway's messages are single-line, not multi-line diffs).

## v1.4.1

Patch release for two issues surfaced right after v1.4.0 rolled out.

### Fixed

- **Saving any Settings panel no longer 400's when a monitored port has a masked secret.** Reported pattern: user changes VPN IP Badge dropdown → Save → "Validation error: port N (SABnzbd): API key must be entered, not the masked placeholder". Root cause: `handlePutConfig`'s unmask loop matched existing ports strictly by `Port` int. If the Port in the submitted body didn't round-trip cleanly (parsed as 0, or the user edited a port number in the same save), the lookup missed and the `********` sentinel reached `ValidateConfig`, which correctly rejected it. Fix: three-tier match in the unmask loop — Port int → Name → positional index. Any port with a matching prior entry gets its masked credentials resolved before validation runs. New ports (no match on any strategy) still fail validation as intended, so the "genuinely-new-port-with-mask" error path is preserved.

### Changed

- **Toast notifications moved from bottom-right to top-center.** Matches Clonarr's pattern. Bottom-right was easy to miss on wide screens when the user's focus was mid-page — top-center puts success/error feedback right where the user is already looking. No behaviour change beyond position + slightly larger shadow for visibility against the main content.

## v1.4.0

**⚠️ Breaking change:** Authentication is now enabled by default (Forms + "Disabled for Trusted Networks", matching the Radarr/Sonarr pattern). On first run after upgrade, vpn-gateway redirects to `/setup` to create an admin username and password. Homepage widgets hitting `/api/stats/widget` continue to work without auth (the widget endpoint is explicitly public — no secrets, no enumeration); other `/api/*` endpoints now require the API key (Settings → Security) sent as `X-Api-Key` header.

### Added

- **Authentication (Radarr/Sonarr pattern)** — `/config/auth.json` stores the bcrypt-hashed password + API key. Three modes:
  - `forms` (default): login page + session cookie, 30-day TTL
  - `basic`: HTTP Basic behind a reverse proxy
  - `none`: auth disabled (requires password-confirm to enable — catastrophic blast radius)
- **Authentication Required** — `enabled` (every request needs auth) or `disabled_for_local_addresses` (default — LAN bypasses)
- **Trusted Networks** — user-configurable CIDR list of what counts as "local". Empty = Radarr-parity defaults (10/8, 172.16/12, 192.168/16, link-local, IPv6 ULA, loopback). Narrow the list (`192.168.0.0/24`, `192.168.0.5/32`) for tighter control
- **Trusted Proxies** — required when vpn-gateway sits behind a reverse proxy so `X-Forwarded-For` is trusted
- **Env-var override for trust-boundary config** — set `TRUSTED_NETWORKS` and/or `TRUSTED_PROXIES` in the Unraid template or `docker-compose.yml` to pin values at host level. When set, the UI shows the field as locked and rejects edits — the trust boundary can only be changed by editing the template and restarting
- **API key** — auto-generated on first setup, rotatable from the Security panel. Send as `X-Api-Key: <key>` header (preferred) or `?apikey=<key>` query param (legacy — leaks to access logs). For Homepage widgets, scripts, Uptime Kuma
- **Change password** — from the Security panel. Requires current password. Invalidates all other sessions
- **CSRF protection** — double-submit cookie pattern on all state-mutating requests. Transparent to browser users; API key requests bypass
- **Security headers** — `X-Frame-Options: DENY`, `X-Content-Type-Options: nosniff`, `Referrer-Policy: same-origin`
- **Security panel in Settings** — mode/Required dropdowns, Trusted Networks + Trusted Proxies inputs (disabled + amber banner when env-locked), Session TTL, API key view/copy/regenerate, Change Password, Disable-auth modal (requires current password), no-auth warning banner at top of UI when `authentication=none`
- **Credential masking** on `/api/config` — qBittorrent passwords, Dispatcharr password, SABnzbd API key round-trip as `********`. Empty-on-unchanged-edit preserves stored value on save
- **Public health endpoint** — `/api/health` returns `{"ok":true}` with no auth, for Docker HEALTHCHECK / Uptime-Kuma / reverse-proxy probes
- **Public stats widget** — `/api/stats/widget` stays public so existing Homepage installs keep working after upgrade (same risk profile as `/api/health` — no secrets, no enumeration)
- **qBit port auto-sync** — replaces the `claabs/qbittorrent-port-forward-file` sidecar. When the PIA/Proton tunnel rotates the forwarded port, vpn-gateway reads `/config/wireguard/forwarded_port` every 30 s and pushes the new value to the opt-in qBit instance via `setPreferences`. Validator enforces at most one qBit instance with auto-sync enabled (PIA gives one port per tunnel). Last-synced value persisted in history so re-enables don't re-push a stale port. Per-port auth backoff: 3 consecutive auth failures triggers a 15-minute cooldown so we can't trigger a qBit IP-ban or spam the log
- **qBittorrent Username + Password** — qBit instances with `LocalHostAuth=true` (the default for most setups) now authenticate via the usual login flow. Per-port SID-cookie cache, 401 retry on cookie expiry, dedicated 15 s write-client for `setPreferences` calls. The empty-credentials path is preserved — instances with `LocalHostAuth=false` continue to work without authentication
- **VPN IP badges on dashboard** — shows the server-side exit IP (parsed from `[Peer] Endpoint` in `wg0.conf`, `wg show` preferred when available). Optional second badge for the internal tunnel IP (10.x, parsed from `ip -4 addr show wg0`). Per-badge toggle: Off / Server / Tunnel / Both. Works with PIA, Proton, TorGuard, AirVPN, generic WireGuard — any provider whose hotio-managed `wg0.conf` has a standard `[Peer] Endpoint` line
- **Forwarded Ports on dashboard** — lists ports visible to vpn-gateway from two sources, union displayed: static `$VPN_PORT_REDIRECTS` env var (TorGuard / Mullvad-PF / AirVPN / generic, set in Unraid template) and dynamic `/config/wireguard/forwarded_port` file (PIA auto-PF + Proton NAT-PMP, hotio writes + refreshes). Per-source badge labels it as static or auto. Display mode: Off / Auto (hide when empty) / All (always show). Hide the whole card when both sources empty (Mullvad without PF)
- **IP/Port info row under card-title** — condenses exit IP, tunnel IP, and forwarded ports into a single compact row on the dashboard header with live change-tracking (flash-highlight on port rotation)
- **UI Scale toggle** — Settings → Tools → UI Scale (Compact 100% / Default 110% / Large 120%). Applies to the entire app including graphs and tooltips via `document.documentElement.style.zoom`. Persisted per-browser in localStorage so different devices can pick independently

### Changed

- **Base image** — hotio/base:alpinevpn bumped from the 2026-02-23 pin to 2026-04-17 (Alpine 3.21→3.22 refresh + service-pia / service-healthcheck 4-space indent fix upstream)
- **Go toolchain** — 1.25 + toolchain 1.25.9
- **Go UI package layout** — flat `ui/` split into `ui/{auth,netsec}/` subpackages; `safego` / `atomic` helpers for panic recovery and safe file writes
- **Cookie names** — new `vpngw_session` + `vpngw_csrf` (no prior sessions exist for auth, so no break)
- **Browser autofill suppression on credential fields** — qBit / Dispatcharr / SABnzbd password inputs carry `autocomplete="new-password"` + `data-1p-ignore` + `data-lpignore` + `data-bwignore` so Chrome + 1Password + LastPass + Bitwarden stop offering to save or prefill them (they were offering credentials from random unrelated sites)

### Security

- First-run forces the `/setup` wizard — no default credentials
- bcrypt cost 12; password verify is timing-equalized (prevents user-enumeration via response timing)
- Session persistence via atomic write to `/config/sessions.json` (survives container restart). Session cleanup goroutine wrapped in `safeGo` so a panic can't kill the process
- CIDR min-mask enforced (`/8` IPv4, `/16` IPv6) to reject mis-typed host bits masking as subnets
- Atomic writes on all state files (`/config/.traffic-ui.json` at 0600, `/config/.traffic-stats.json` at 0644) with crypto/rand-suffixed tmp + rename (trap T71) so two concurrent writers can't corrupt each other
- Log-injection guards on user-supplied strings that reach `log.Printf`
- `Cache-Control: no-store` on every `/api/*` response
- Generic 400 on JSON parse errors — raw `json.Unmarshal` error strings leaked byte offsets and field names in prior versions
- Concurrent PUT `/api/config` serialized with a mutex so two admin saves can't lose each other's updates
- Full audit trail in `docs/security-implementation-baseline.md` T1–T80

### Fixed

- **First-boot race** — `svc-webui` now depends on `svc-traffic` in s6-rc so the UI process cannot start before `traffic.conf` is seeded. Previously a lucky scheduler ordering produced a crash-loop on fresh installs
- **Env-lock reject-on-no-change** — partial PUTs (Bandwidth / Schedule / Security saves) no longer 403 when `TRUSTED_NETWORKS` / `TRUSTED_PROXIES` env var is set but the on-disk value differs. Env-locked fields now accept submissions that match EITHER the effective value OR the existing on-disk value
- **Test button for saved ports** — `POST /api/test-port` now resolves the `********` credential-mask sentinel by looking up the port in the on-disk config. Before: every "Test" click on a saved entry failed with auth error, even when stored credentials were correct
- **Session-expiry mid-edit** — saves, API-key regeneration, and password change now redirect to `/login` on 401 instead of showing a generic "Failed to save" toast. Handled centrally in the fetch wrapper so ~50 API call sites across the UI inherit the behavior without per-call boilerplate
- **Alpine `:style` vs `x-show` conflict** — an initial implementation of the VPN IP badge used `:style="... ? 'margin-left:auto' : ''"` which replaced the entire inline style attribute and wiped the `display:none` that `x-show` sets. Fixed by switching to object syntax `{marginLeft: ...}` so Alpine sets `element.style.marginLeft` directly without touching `display`
- **VPN IP semantic correction** — a pre-release draft of the VPN IP badge showed the client-side tunnel address (read from `ip addr show wg0`). Users expect "VPN IP" to mean the server-side exit IP visible externally. Final implementation parses `Endpoint` from the `[Peer]` section of `wg0.conf` (or `wg show` when available), which is what hotio logs on startup
- **Static forwarded-port display** — first cut showed `55000→55000/tcp` per `VPN_PORT_REDIRECTS` entry. Container port + protocol are Docker implementation details and noise for the dashboard — now just the VPN port number, symmetric with the dynamic-port display

### Notes for upgraders

- First boot redirects to `/setup`. Choose a strong password (≥10 chars, 2+ of upper/lower/digit/symbol)
- If you access vpn-gateway from the same LAN the host is on, the default "Disabled for Trusted Networks" mode will skip login for you — no change in day-to-day UX
- Homepage widget pointing at `/api/stats/widget` keeps working — endpoint stays public
- Homepage widget pointing at any other `/api/*` endpoint: add the API key from Settings → Security, send as `X-Api-Key` header
- Lost your password: stop the container, delete `/config/auth.json` (credentials only — no schedule / bandwidth data), restart. The setup wizard will run again
- Env-lock your trust boundary in the Unraid template: add `TRUSTED_NETWORKS` with your LAN CIDR and `TRUSTED_PROXIES` with your reverse-proxy IP. UI will show both fields as locked with an amber banner so misconfigs are obvious

## v1.3.0

### Features
- **Multi-service monitoring** — SABnzbd and Dispatcharr pollers alongside qBittorrent. ServicePoller interface with registry pattern for extensibility
- **Dispatcharr integration** — JWT authentication, Active Streams panel on Traffic tab showing channel names/clients/codec, credential masking on API responses
- **SABnzbd integration** — Session byte tracking from server_stats deltas, gap detection for downtime handling
- **nft byte counters for Dispatcharr** — Real-time 3s traffic updates using nftables counters instead of API polling. Smooth graphs without impacting Dispatcharr's stream delivery
- **Custom confirm modal** — Replaces native browser confirm() dialogs

### Improvements
- **Dispatcharr API throttling** — Active Streams panel polls API every 30s; traffic data uses nft counters with no API calls
- **Period Summary explanation** — Simplified universal text explaining VPN total vs per-service difference
- **Service Monitoring settings** — Clarified port field with description text and tooltip
- **8 KiB body cap** on `/api/test-port` (DoS hardening)
- **Multi-arch builds** (amd64 + arm64 via QEMU)

## v1.2.14

### Features
- **Homepage widget endpoint** — New `/api/stats/widget` returns pre-formatted stats for [Homepage](https://gethomepage.dev/) dashboards. Fields: `dlSpeed`, `ulSpeed`, `totalDl`, `totalUl`, `dailyDl`, `dailyUl`. Values are human-readable (e.g., "23.0 MB/s", "6.95 TB") — no client-side formatting needed.

## v1.2.13

### Improvements
- **UI remembers last tab** — Selected tab (Config/Traffic/Stats) persists across page reloads via localStorage

## v1.2.12

### Bug fixes
- **Slow container shutdown (10s → 3s)** — svc-traffic's EXIT trap ran `sleep infinity` on every exit, including normal shutdowns. Docker waited the full 10s stop timeout before force-killing. Now exits cleanly on SIGTERM with proper nftables cleanup

### Improvements
- **Setup guide: Extra Parameters cleanup** — Added warning to remove `--hostname` and `--cap-add=NET_ADMIN` from qBittorrent containers when using container network mode. `--hostname` prevents startup, `NET_ADMIN` is only needed on vpn-gateway
- **Setup guide: restart troubleshooting** — Documented Docker limitation where dependent containers lose network after gateway restart. Added Unraid workaround (force recreate via dummy edit) and Docker Compose `depends_on` solution

## v1.2.11

### Bug fixes
- **UI showed container ID as title** — Users without `--hostname` set saw a hex container ID in the header instead of the product name. Now always shows "VPN Gateway"

### Improvements
- **Pinned version as default** — Unraid template now defaults to a pinned version tag instead of `latest`, preventing unexpected updates that can take down containers routed through the gateway
- **README uses pinned tags** — All examples and install instructions use pinned version tags with a prominent warning against using `latest`

## v1.2.10

### Bug fixes
- **Stats tooltip showed 0** — Tooltip on Stats tab download/upload charts showed "Total 0" when only VPN total was visible (no qBit ports configured or toggled off). Was summing port values instead of using actual VPN total.

## v1.2.9

### Features
- **Built-in Docker healthcheck** — Verifies WireGuard tunnel (peer handshake) and web UI (`/api/stats/latest`) every 30s. No more need for `--health-cmd` in Extra Parameters

### Improvements
- **Unraid template: qBit port** — Template now includes a qBittorrent Web UI port field (7075) so users see it during install

## v1.2.8

### Improvements
- **Unlimited rule display** — Rules with rate 0 now show "Unlimited" in header instead of "↓0 ↑0 MB/s"
- **Default rate in header** — When no schedule rules are active but bandwidth limiting is on, the header now shows the default rate
- **Schedule hint** — Added "Set rate to 0 for unlimited" to schedule description
- **Unraid Community Apps** — Added Unraid installation instructions to README

## v1.2.7

### Improvements
- **TiB precision** — Volume totals now show 2 decimal places at TiB scale (e.g. "28.03 TiB" instead of "28.0 TiB"), so changes are visible without needing ~100 GiB of new traffic

## v1.2.6

### Improvements
- **Port monitoring docs** — UI and README now clarify that per-service stats only support qBittorrent (other apps still benefit from rate limiting and total VPN stats)

## v1.2.5

### Features
- **Dynamic stats grouping** — Volume charts auto-select day/week/month grouping based on available data (max ~60 points). 30d now shows 30 daily points instead of ~4 weekly
- **Unraid template** — Added `unraid-template.xml` with correct GHCR icon URL
- **Root icon** — `icon.png` in repo root for consistent Unraid/GitHub branding

### Bug fixes
- **Time parsing panic** — Malformed schedule time in manual config (e.g. missing colon) caused index out of bounds crash. Now safely skips invalid rules
- **Silent config errors** — Invalid numeric values in `traffic.conf` (e.g. `DEFAULT_DOWN=abc`) silently became 0. Now logs warnings
- **Channel close race** — Rapid SSE disconnections could panic on double channel close. Added existence check before closing
- **SSE reconnect race** — Manual `connectSSE()` calls during 3s reconnect timeout were silently dropped. Now cancels pending timer and connects immediately
- **parseInt radix** — Added explicit radix 10 to all `parseInt()` calls
- **Config copy error** — Silent failure if `/config` is read-only on first run. Now logs error message

## v1.2.4

### Features
- **Version footer** — App version displayed in UI footer (injected via build-time ldflags)

## v1.2.3

### Bug fixes
- **Stats volume accuracy** — Fixed inaccurate 6h/24h volume calculations when using downsampled data
- **Per-service graph** — Fixed graph showing only download in Both mode
- **Volume (All)** — Added All-time period option to volume charts
- **Traffic monitoring docs** — Added bandwidth monitoring documentation to README

## v1.2.2

### Features
- **App icon** — Favicon in browser tab, icon in UI header next to container name
- Icon files (`icon1.png`, `icon2.png`) available in repo root for Unraid template

## v1.2.1

### Features
- **Accurate traffic stats** — VPN throughput corrected by subtracting nft-dropped packets. Previously, wg0 counters included packets that the rate limiter subsequently dropped, inflating speeds by ~25%. Now shows actual throughput matching the configured rate limit (within ~3%)
- **Stats tab redesign** — Bar charts replaced with stacked area charts (separate Download/Upload). Smooth bezier curves, gradient fills, live updates every 3 seconds for short periods
- **Short period stats** — New 1h/6h/24h period options on Stats tab with 1-min/5-min/15-min buckets for granular volume tracking
- **VPN total toggle** — Stats volume charts show VPN total as background area alongside per-service stacked overlay. Total is always available, even without service ports configured
- **Summary table** — Period Summary replaces the old period totals grid. Shows per-service DL/UL/Total/Share%/Avg with VPN total row and overhead explanation
- **Rule change grace period** — 10-second cooldown after nft rule changes suppresses burst spikes in peak/avg/graph while keeping live speed display real-time
- **Per-service daily volumes** — Fixed inaccurate volume tracking that used `rate × interval` approximation. Now uses actual byte deltas from service API session counters
- **Traffic tooltip** — Redesigned with column layout (Total + per-service rows with DL/UL). Rate limit shown in tooltip instead of static graph line (which was misleading with changing limits)

### Changes
- Default UI port changed from 8090 to **6050** (configurable via `UI_PORT` env var)
- Stats tab service toggles now include VPN total button
- Data point dots hidden on short-period charts (shown only with ≤14 points)
- Improved text readability (schedule notes, header description)
- Per-service Total DL/UL correctly resets when using Reset Statistics

### Bug fixes
- **Peak exceeded configured limit** — wg0 `rx_bytes` counted packets dropped by nft shaper, inflating all rate calculations. Fixed by reading nft drop counters and subtracting from wg0 deltas
- **Reset didn't clear per-service totals** — Service cumulative bytes jumped back to qBit session total after reset. Fixed with session offset tracking
- **Reset didn't clear graph data** — Traffic graph and stats history retained pre-reset data. Now properly cleared on reset
- **Share% mixed data sources** — When port data was partially available, percentage denominator mixed wg0 and service data. Now uses consistent service-only denominator

## v1.2.0

**Base image:** `ghcr.io/hotio/base:alpinevpn@sha256:a3f171bc00b03218907c6bd6530e4231446def5ed2e8ebed53927ab2693919c7` (2026-02-23)

### Features
- **Traffic tab** — Live throughput graphs (1h/6h/24h/72h) with smooth bezier curves, DL/UL toggle, rate limit line, per-instance overlay lines
- **Stats tab** — Daily/weekly/monthly volume bar charts with stacked per-service breakdown, period selector (7d/30d/3m/6m/12m/All), auto-grouping, tooltips with percentages
- **qBit API integration** — Per-service traffic stats via qBittorrent WebUI API (replaces nft port counters)
- **Persistent statistics** — Ring buffer (72h) + daily volumes (365 days) + cumulative totals saved to disk, survive restarts
- **Always-visible status header** — Live speed, peak/avg 24h, volume 24h, active rule indicator
- **Per-service bar charts** — Stacked bars with total reference, custom colors via color picker, toggle visibility
- **Reset stats** — Clear all historical data for fresh start after adding port monitoring
- **Container hostname** — UI title and labels use container name automatically
- Collapsible config sections (Settings closed by default, Schedule open)
- Period totals table with per-service avg and percentage breakdown

## v1.1.0

**Base image:** `ghcr.io/hotio/base:alpinevpn@sha256:a3f171bc00b03218907c6bd6530e4231446def5ed2e8ebed53927ab2693919c7` (2026-02-23)

### Features
- **Web UI** — Configure schedule rules, default rates, and burst buffer from a browser (port 8090)
- Effective schedule summary — auto-generated text showing what rates apply when, with rule references
- Collapsible summary view
- Dual config source — edit via UI or manually in traffic.conf (newest file wins)
- UI config stored as JSON alongside bash config for lossless round-trips
- Input validation (time format, day names, rate bounds 0-10000 MB/s)
- Per-section save buttons (Settings + Schedule)

### CI
- `dev` tag built on every push to main (for testing)
- `latest` + semver tags only built on version tags
- `v` prefix on Docker tags (v1.1.0, v1.1, v1)

## v1.0.0

**Base image:** `ghcr.io/hotio/base:alpinevpn@sha256:a3f171bc00b03218907c6bd6530e4231446def5ed2e8ebed53927ab2693919c7` (2026-02-23)

### Features
- nftables bandwidth management (upload + download)
- Time-based scheduling with midnight carry-over
- Config hot-reload (10s polling)
- VPN reconnect recovery (verify watchdog every 60s)
- Configurable burst buffer for smooth TCP throughput
- Config version upgrade system (preserves user values on image update)
- Gap-tolerant schedule numbering (e.g., rules 1, 3, 5)
- Schedule-aware startup (applies correct rate on restart, not just defaults)

### Bug fixes
- **crond output lost** — Schedule triggers and verify watchdog output was silently discarded by BusyBox crond (no mail transport in Alpine). Fixed by redirecting crontab output to `/proc/1/fd/1` (Docker log).
- **Duplicate crond processes on config reload** — BusyBox `crond` daemonizes by default, so `$!` captured the parent PID which exits immediately. The `kill` on config reload targeted a dead process while the real daemon accumulated. Fixed by starting crond with `-f` (foreground mode).

### Notes
- Pinned to hotio base digest for reproducible builds
- To downgrade: use a specific version tag (e.g., `ghcr.io/prophetse7en/vpn-gateway:v1.0.0`)
