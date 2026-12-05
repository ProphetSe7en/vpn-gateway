# --- Stage 1: Build web UI ---
FROM golang:1.27.3-alpine AS builder
WORKDIR /build
COPY ui/ .
RUN go mod download
ARG APP_VERSION=1.4.11
RUN CGO_ENABLED=0 go build -o vpn-gateway-ui -ldflags="-s -w -X main.Version=${APP_VERSION}" .

# --- Stage 2: Runtime ---
# hotio/base:alpinevpn digest pinned for reproducible builds.
# Version mapping (see README § Base Image History):
#   v1.2.x - v1.3.x → 2026-02-23 (a3f171bc…) — Alpine 3.21
#   v1.4.0 - v1.4.2 → 2026-04-17 (f34cfccf…) — Alpine 3.21→3.22 refresh + service-pia / service-healthcheck 4-space indent fix
#   v1.4.3          → 2026-05-17 (38fffcf0…) — Alpine 3.23, s6-overlay 3.2.3.0
#   v1.4.4          → 2026-06-30 (496a867c…) — Alpine 3.23.5 point release; OpenSSL 3.5.7, expat 2.8.2, ca-certificates security patches. nftables / wireguard-tools / iproute2 / s6-overlay unchanged.
#   v1.4.5          → 2026-09-10 (71f47b74…): s6-overlay 3.2.3.2 (s6-rc 0.7.0.0); OpenSSL 3.5.8, curl 8.22 security patches. nftables / wireguard-tools / iproute2 unchanged.
#   v1.4.6 - v1.4.8 → 2026-10-06 (15442e78…): Alpine 3.23.6; OpenSSL 3.5.9, ca-certificates, expat, pcre2, unbound 1.25.2, tzdata security patches. init-wireguard now sets the link MTU from the wg conf (default 1420, same as the kernel default before). s6-overlay / nftables / wireguard-tools / iproute2 unchanged.
#   v1.4.9 - v1.4.10 → 2026-11-06 (b6cddd70…): Alpine 3.23.8; ca-certificates 20261020, curl 8.23, expat 2.10, musl, zlib, python3, tzdata security patches. Every s6 script byte-identical to the previous pin; s6-overlay / nftables / wireguard-tools / iproute2 unchanged.
#   v1.4.11+        → 2026-12-02 (b0073bca…): OpenSSL 3.5.10, busybox, apk-tools, expat 2.11, libffi 3.8, zstd 1.6 security and maintenance updates. Only packages.txt changed upstream; s6 scripts, s6-overlay, nftables, wireguard-tools, iproute2 and unbound unchanged.
# The runtime stage also runs apk upgrade, so fixes Alpine publishes after
# the pinned base was built are picked up on every build.
# To check current upstream: docker pull ghcr.io/hotio/base:alpinevpn && docker inspect --format '{{.RepoDigests}}' ghcr.io/hotio/base:alpinevpn
#
# The user bundle lives in /etc/s6-overlay/user-bundles.d/user/ (s6-overlay >= 3.2.3.1).
# Never recreate /etc/s6-overlay/s6-rc.d/user/: when that directory exists, s6-overlay
# ignores user-bundles.d entirely and the hotio services (healthcheck, unbound,
# port forwarding, privoxy) silently stop starting.
FROM ghcr.io/hotio/base@sha256:b0073bcad1c318ba5cedcb0f06bf93f6cbabd9a02d05c829ed952bab3e88f009

LABEL maintainer="ProphetSe7en" \
      description="VPN gateway with nftables bandwidth limiting, scheduling, and web UI"

COPY root/ /
COPY traffic.conf.sample /traffic.conf.sample
COPY --from=builder /build/vpn-gateway-ui /vpn-gateway-ui

RUN apk upgrade --no-cache && \
    chmod +x /usr/local/bin/nft-apply \
             /usr/local/bin/healthcheck \
             /etc/s6-overlay/s6-rc.d/svc-traffic/run \
             /etc/s6-overlay/s6-rc.d/svc-traffic/finish \
             /etc/s6-overlay/s6-rc.d/svc-webui/run \
             /vpn-gateway-ui

HEALTHCHECK --interval=30s --timeout=10s --start-period=30s --retries=3 \
  CMD /usr/local/bin/healthcheck
