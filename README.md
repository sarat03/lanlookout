<div align="center">

<img src="assets/logo.svg" width="96" height="96" alt="LanLookout logo" />

<h1>LanLookout</h1>

<p>
  <strong>A self-hosted home network monitor that discovers every LAN device, fingerprints OS/model, tracks internet health, flags risky open services, and correlates per-device DNS queries.</strong>
</p>

<p>
  <a href="LICENSE">
    <img src="https://img.shields.io/badge/license-MIT-blue?style=flat-square" alt="License: MIT" />
  </a>
  <a href="https://github.com/sarat03/lanlookout/releases/latest">
    <img src="https://img.shields.io/github/v/release/sarat03/lanlookout?style=flat-square&color=blue" alt="Latest Release" />
  </a>
  <img src="https://img.shields.io/badge/stack-Go%201.25%20%C2%B7%20SolidJS%20%C2%B7%20SQLite%20%2F%20PostgreSQL-24292f?style=flat-square" alt="Stack: Go 1.25, SolidJS, SQLite / PostgreSQL" />
  <img src="https://img.shields.io/badge/docker-linux%2Famd64%20%C2%B7%20linux%2Farm64-0db7ed?style=flat-square&logo=docker&logoColor=white" alt="Docker: linux/amd64, linux/arm64" />
</p>

<p>
  <a href="#quick-start">
    <img src="https://img.shields.io/badge/Run_with_Docker-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Run with Docker" />
  </a>
  <a href="https://github.com/sarat03/umbrel-apps">
    <img src="https://img.shields.io/badge/Install_on_UmbrelOS-Community_Store-5351FB?style=for-the-badge" alt="Install on UmbrelOS via Community App Store" />
  </a>
  <a href="#build-from-source">
    <img src="https://img.shields.io/badge/Build_from_Source-24292f?style=for-the-badge&logo=go&logoColor=white" alt="Build from Source" />
  </a>
</p>

<p><sub>Self-hosted LAN monitor · Runs via Docker (ghcr.io/sarat03/lanlookout:latest), <a href="https://github.com/sarat03/umbrel-apps">UmbrelOS Community Store</a>, or Go binary · Opens at http://localhost:8840</sub></p>

<p>
  <a href="#why-lanlookout">Why LanLookout</a> ·
  <a href="#how-it-works">How It Works</a> ·
  <a href="#features">Features</a> ·
  <a href="#quick-start">Quick Start</a> ·
  <a href="#security--scope">Security &amp; Scope</a> ·
  <a href="#build-from-source">Build from Source</a>
</p>

</div>

```sh
docker run --name lanlookout \
  -e "IFACES=eth0" \
  -e "TZ=Europe/London" \
  --network="host" \
  -v ~/.dockerdata/lanlookout:/data/lanlookout \
  ghcr.io/sarat03/lanlookout:latest
```

<p align="center"><img src="assets/hosts.jpg" alt="LanLookout Hosts dashboard" width="100%" /></p>

---

## Why LanLookout

LanLookout compiles to a single static Go binary (`CGO_ENABLED=0`) with an embedded SolidJS web UI and stores state locally in SQLite (`scan.db`) or PostgreSQL — no external cloud, controller, or multi-container stack required. It pairs active `arp-scan` sweeps and optional dnsmasq DHCP lease parsing with passive mDNS/Bonjour, UPnP/SSDP, and DHCP listening, then layers internet outage/speed monitoring, risky-port security checks, and Pi-hole/AdGuard Home DNS correlation on top.

| | LanLookout | Basic ARP/Ping Scanners &amp; Router Portals |
|---|---|---|
| **Privacy &amp; Hosting** | Self-hosted on your LAN (`scan.db` or PostgreSQL); zero vendor cloud or telemetry | Cloud-tethered router apps or fragmented local scripts |
| **Device Identification** | `arp-scan` + dnsmasq DHCP leases + passive mDNS/Bonjour, UPnP/SSDP, and DHCP fingerprinting | MAC OUI vendor lookup only |
| **Security &amp; Internet Health** | Built-in risky-port audit (Telnet, ADB, Docker API, Redis, SMB, etc.), UPnP IGD check, latency/outage history, public IP tracking, and speed tests | Requires separate uptime, port-scan, and speed-test tools |
| **Per-Device DNS &amp; Threats** | Reads Pi-hole (v6+) and AdGuard Home query logs; alerts on hosts-format threat lists (e.g., URLhaus) | No per-device DNS visibility or threat-list alerting |
| **Alerts &amp; Integrations** | Shoutrrr (Discord, Telegram, Slack, Gotify, ntfy, Pushover, Matrix, email, webhooks), Home Assistant MQTT discovery, Prometheus `/metrics`, InfluxDB2, REST/Swagger, CSV | Limited webhooks or vendor-locked notifications |
| **Footprint &amp; License** | Single static Go binary or `linux/amd64` + `linux/arm64` Alpine image; MIT License | Heavy stacks or proprietary firmware |

---

## How It Works

```mermaid
flowchart LR
    Active["Active Discovery (arp-scan + DHCP Leases)"] --> Engine["LanLookout Go Engine (SQLite or PostgreSQL)"]
    Passive["Passive Fingerprinting (mDNS / UPnP / DHCP)"] --> Engine
    External["Pi-hole v6+ / AdGuard Home & WAN Checks"] --> Engine
    Engine --> Web["Embedded SolidJS Web UI & REST / Swagger API"]
    Engine --> Outputs["Alerts & Telemetry (Shoutrrr, HA MQTT, Prometheus, InfluxDB2)"]
```

---

## Features

### Discovery &amp; Device Fingerprinting

- **Active LAN Scanning**: Discovers hosts via `arp-scan` across one or more interfaces (`IFACES`) or custom VLAN/`docker0` argument strings (`ARP_STRS` / `ARP_STRS_JOINED`), with support for custom `mac-vendor.txt` overrides (see [FAQ.md](FAQ.md)).
- **DHCP Lease Fallback**: Optionally reads dnsmasq-format lease files (`DHCP_LEASES`, such as Pi-hole `/etc/pihole/dhcp.leases` or OpenWrt `/tmp/dhcp.leases`) to catch devices `arp-scan` missed and keep active leases marked online.
- **Changing MAC Addresses**: Phones and laptops can make up a private MAC address and change it. LanLookout labels such addresses, suggests when a new one looks like a device you already have (same announced name, or same model right after the old one went quiet) and lets you link the two, keeping name, owner, tags and history. Nothing is linked without you, and a link can be undone.
- **Passive Protocol Identification**: Listens to **mDNS/Bonjour**, **UPnP (SSDP)**, and **DHCP** traffic to infer device model, OS, advertised services, and device type.
- **Per-Device Controls**: Assign custom names, device types, and tags; inspect online history and uptime; run on-demand port scans; and send Wake-on-LAN magic packets.

### Internet Health &amp; Security Audit

- **Internet Availability &amp; Speed**: Tracks latency to `1.1.1.1` / `8.8.8.8` / `9.9.9.9`, records outage history, monitors public IP changes (`PUBLIC_IP_URL`), and runs scheduled or on-demand speed tests against Cloudflare-style `/__down` and `/__up` endpoints (`SPEED_URL`).
- **Risky Service Detection**: Periodically or manually scans online devices for exposed services that are hazardous on a home LAN (such as FTP, Telnet, Windows RPC, NetBIOS/SMB, RTSP, unencrypted MQTT, unauthenticated Docker API `2375`, MySQL, RDP, PostgreSQL, Android ADB `5555`, VNC, Redis, Elasticsearch, Memcached, MongoDB, HTTP admin, and SSH) with severity levels and remediation advice.
- **Router UPnP Check**: Inspects whether the router allows UPnP port forwarding and explains how to lock it down.

### Per-Device DNS &amp; Threat Alerting

- **Pi-hole &amp; AdGuard Home Integration**: Pulls query logs from Pi-hole (v6+) or AdGuard Home to display top queried domains and blocked lookups per device.
- **Threat-List Matching**: Refreshes a daily hosts-format threat list (such as URLhaus) and fires alerts when any LAN host looks up a listed domain.
- **Alert Rules &amp; Quiet Hours**: Trigger notifications for newly joined unknown devices, watched device offline/online transitions, known device IP changes, internet outages, public IP changes, new risky ports, and threat-list lookups — with per-alert toggles, `QUIET_FROM`/`QUIET_TO` quiet hours, and a **History → Recent events** log.
- **Shoutrrr Delivery**: Routes notifications to Discord, Telegram, Slack, email, Gotify, ntfy, Pushover, Matrix, generic webhooks, and other [Shoutrrr services](https://shoutrrr.nickfedor.com/services/overview/).

### Integrations, UI &amp; API

- **Home Assistant**: Publishes each host as a `connectivity` binary sensor via [MQTT discovery](https://www.home-assistant.io/integrations/mqtt/#mqtt-discovery).
- **Metrics &amp; Time-Series**: Exposes a Prometheus `/metrics` endpoint and exports measurements to InfluxDB2.
- **Web UI &amp; API**: Mobile- and desktop-friendly SolidJS UI with [Bootswatch](https://bootswatch.com) themes (`THEME`, built in, no CDN) and `dark`/`light` mode (`COLOR`), CSV export, and a REST API documented via Swagger UI at `/swagger/index.html` (see [docs/API.md](docs/API.md)).

### Screenshots

| Internet Health | Security Audit | Host Details |
|---|---|---|
| ![Internet Health](assets/internet.jpg) | ![Security Audit](assets/security.jpg) | ![Host Details](assets/host.jpg) |
| Latency, outages, public IP &amp; speed tests | Risky-port checks &amp; UPnP IGD audit | Per-host uptime, ports, WoL &amp; DNS logs |

---

## Quick Start

> [!IMPORTANT]
> **Host Networking Is Required**
> LanLookout must run with `--network="host"` (or `network_mode: host` in Compose). Layer-2 `arp-scan` sweeps and passive mDNS/UPnP/DHCP listening only function on the host's network namespace; passive DHCP identification also requires UDP port `67` to be free.

### Docker

```sh
docker run --name lanlookout \
  -e "IFACES=eth0" \
  -e "TZ=Europe/London" \
  --network="host" \
  -v ~/.dockerdata/lanlookout:/data/lanlookout \
  ghcr.io/sarat03/lanlookout:latest
```

Open `http://<server-ip>:8840` in your browser. Set `IFACES` to the interface(s) you want to scan (list available interfaces with `ip link show` or `netstat -i`). A ready-to-edit [`docker-compose.yml`](docker-compose.yml) is included in the repository.

### UmbrelOS (Community App Store)

If you run [UmbrelOS](https://umbrel.com), you can install LanLookout with one click from the [sarat03/umbrel-apps](https://github.com/sarat03/umbrel-apps) community store:

1. Open **Umbrel → App Store → ⋯ → Community App Stores** and add `https://github.com/sarat03/umbrel-apps`.
2. Open the **Sarat** store → **LanLookout** → **Install** (runs on port `8841`).

### Binary / Host Install

Build the binary (`cd backend && go build -o lanlookout ./cmd/lanlookout`), install `arp-scan` and `tzdata`, and run with privileges for raw ARP/packet capture:

```sh
sudo ./lanlookout -d /path/to/data
```

Systemd (`backend/configs/lanlookout.service`) and OpenRC (`backend/configs/lanlookout`) service files are included for host deployments, and [`backend/.goreleaser.yaml`](backend/.goreleaser.yaml) defines `.deb`, `.rpm`, and `.apk` packaging targets.

<details>
<summary><strong>Configuration Reference (Environment Variables &amp; <code>config_v2.yaml</code>)</strong></summary>

<br />

Settings can be edited in the web UI (**Settings**), in `config_v2.yaml` inside the data directory (lowercase keys), or via environment variables. An empty environment variable disables that option.

#### Basic

| Variable | Description | Default |
|---|---|---|
| `TZ` | Timezone for timestamps and quiet hours | |
| `HOST` | Listen address | `0.0.0.0` |
| `PORT` | Web GUI and API port | `8840` |
| `ALLOWED_HOSTS` | Public domain names you open the UI with directly on its port, comma-separated (e.g., `nas.example.com`). Not needed for IP addresses, plain names, `.local`/`.lan`-style names, or a reverse proxy on another port | |
| `THEME` | Lowercase [Bootswatch](https://bootswatch.com) theme name | `cosmo` |
| `COLOR` | Background mode: `light` or `dark` | `dark` |
| `SHOUTRRR_URL` | [Shoutrrr](https://nicholas-fedor.github.io/shoutrrr/) notification URL | |

#### Scanning &amp; Database

| Variable | Description | Default |
|---|---|---|
| `IFACES` | Space-separated interface names to scan (see [docs/VLAN_ARP_SCAN.md](docs/VLAN_ARP_SCAN.md)) | |
| `TIMEOUT` | Interval between scans in seconds | `120` |
| `ARP_ARGS` | Extra `arp-scan` flags applied to every `IFACES` entry (e.g., `-r 1`) | |
| `ARP_STRS` / `ARP_STRS_JOINED` | Custom `arp-scan` command strings for VLANs or bridges (see [docs/VLAN_ARP_SCAN.md](docs/VLAN_ARP_SCAN.md)) | |
| `LOG_LEVEL` | `debug`, `info`, `warn`, or `error` | `info` |
| `TRIM_HIST` | Prune host history older than N hours, `0` = keep everything | `48` |
| `DHCP_LEASES` | Path to a dnsmasq-format lease file (e.g., `/etc/pihole/dhcp.leases`, `/tmp/dhcp.leases`) | |
| `USE_DB` | Database backend: `sqlite` or `postgres` | `sqlite` |
| `PG_CONNECT` | PostgreSQL DSN (e.g., `postgres://user:pass@192.168.0.1:5432/dbname?sslmode=disable`) | |

#### Alerts &amp; Monitoring

| Variable | Description | Default |
|---|---|---|
| `ALERT_NEW` | Alert when an unknown device joins | `true` |
| `ALERT_OFFLINE` | Alert when a watched device goes offline or returns | `true` |
| `ALERT_IP` | Alert when a known device changes IP | `true` |
| `OFFLINE_AFTER` | Missed scans before a watched device is marked offline | `2` |
| `QUIET_FROM` / `QUIET_TO` | Suppress notifications between `HH:MM` server times (supports wrapping past midnight) | |
| `IDENTIFY_ENABLE` | Enable passive mDNS/Bonjour, UPnP (SSDP), and DHCP identification | `true` |
| `NET_CHECK_MIN` | Minutes between internet latency/outage checks (`0` = off) | `5` |
| `PUBLIC_IP_URL` | Plain-text public IP endpoint for IP-change alerts (empty = off) | `https://api.ipify.org` |
| `SPEED_HOURS` | Hours between scheduled speed tests (~25 MB down, ~10 MB up; `0` = manual only) | `0` |
| `SPEED_URL` | Server exposing `/__down` and `/__up` speed-test endpoints | `https://speed.cloudflare.com` |
| `SEC_SCAN_HOURS` | Hours between risky-port security scans (`0` = manual only) | `24` |
| `ALERT_NET` / `ALERT_SEC` / `ALERT_DNS` | Alerts for internet outage / public IP change, new risky ports, and threat-list domains | `true` |

#### Per-Device DNS Logs

| Variable | Description | Default |
|---|---|---|
| `DNS_TYPE` | `pihole` (v6+) or `adguard` (empty = off) | |
| `DNS_URL` | Base URL (e.g., `http://192.168.1.2` or `http://192.168.1.2:3000`) | |
| `DNS_USER` | AdGuard Home username | |
| `DNS_PASS` | Pi-hole app password or AdGuard Home password | |
| `THREAT_LIST_URL` | Daily-refreshed hosts-format blocklist (e.g., `https://urlhaus.abuse.ch/downloads/hostfile/`) | |

#### Integrations (InfluxDB2, Prometheus, Home Assistant MQTT)

| Variable | Description | Default | Example |
|---|---|---|---|
| `INFLUX_ENABLE` | Export metrics to InfluxDB2 | `false` | `true` |
| `INFLUX_SKIP_TLS` | Skip TLS verification for InfluxDB2 | `false` | `true` |
| `INFLUX_ADDR` | InfluxDB2 server URL | | `https://192.168.2.3:8086/` |
| `INFLUX_BUCKET` | InfluxDB2 bucket | | `test` |
| `INFLUX_ORG` | InfluxDB2 organization | | `home` |
| `INFLUX_TOKEN` | InfluxDB2 API token | | |
| `PROMETHEUS_ENABLE` | Expose `/metrics` for Prometheus | `false` | `true` |
| `MQTT_URL` | MQTT broker URL for Home Assistant discovery (empty = off) | | `tcp://192.168.1.10:1883` |
| `MQTT_USER` | MQTT broker username | | |
| `MQTT_PASS` | MQTT broker password | | |

</details>

---

## Security &amp; Scope

> [!WARNING]
> **No Built-In Authentication**
> LanLookout has **no login screen**. Run it only on a trusted network, or place it behind a reverse proxy with authentication. Anyone who can reach port `8840` can view and modify hosts.

- **Cross-Site Browser Protection**: The API refuses requests that other websites, or other apps on the same machine, make through your browser, and refuses unknown public domain names on its own port (`ALLOWED_HOSTS`) to stop DNS rebinding. CLI scripts, `curl`, and Home Assistant remain unaffected.
- **Masked API Secrets**: `/api/config` masks sensitive credentials (`INFLUX_TOKEN`, `MQTT_PASS`, `DNS_PASS`, and userinfo secrets in `SHOUTRRR_URL` / `PG_CONNECT`) before returning configuration JSON to clients.
- **What LanLookout Does Not Do**: LanLookout observes exclusively from inside your LAN. It is not a firewall, cannot block traffic, and cannot verify what is exposed from the WAN. Per-device DNS visibility depends on your Pi-hole or AdGuard Home logs, and passive identification is best-effort based on what devices announce.

---

## Build from Source

### Prerequisites

- **Go** `1.25+`
- **Node.js** and **npm** (only needed if modifying `frontend/`)
- Runtime tools on Linux: `arp-scan` and `tzdata`

### Commands

```bash
# 1. Rebuild and embed the SolidJS frontend (only needed after frontend/src changes)
cd frontend
npm install
make all

# 2. Build and test the Go backend
cd ../backend
go build -o lanlookout ./cmd/lanlookout
go test ./...
```

Additional backend helpers in [`backend/Makefile`](backend/Makefile):

```bash
make check   # go fmt ./... + golangci-lint / golint
make swag    # regenerate Swagger docs in backend/docs/
```

<details>
<summary><strong>Project Structure</strong></summary>

```text
├── frontend/                           # SolidJS + Vite + TypeScript web UI
│   ├── src/
│   │   ├── components/                 # Host panels, config forms, event/history views
│   │   ├── functions/                  # API client, sorting, filtering, CSV export
│   │   └── pages/                      # Home, HostPage, Internet, Security, History, Config
│   └── Makefile                        # Builds and copies bundle into backend/internal/web/public/assets/
├── backend/
│   ├── cmd/lanlookout/                 # Main entrypoint (-d config dir, -n node modules)
│   ├── internal/
│   │   ├── api/                        # Gin REST routes, same-site & secret-masking middleware
│   │   ├── arp/                        # arp-scan runner and parser
│   │   ├── conf/                       # Viper YAML/env config loader & writer
│   │   ├── dnslog/                     # Pi-hole v6+ & AdGuard Home log poller + threat matching
│   │   ├── gdb/                        # GORM SQLite / PostgreSQL persistence
│   │   ├── identify/                   # Passive mDNS/Bonjour, UPnP (SSDP), and DHCP listeners
│   │   ├── influx/                     # InfluxDB2 metric exporter
│   │   ├── leases/                     # dnsmasq DHCP lease parser
│   │   ├── netcheck/                   # Latency, outage detection, public IP, speed test
│   │   ├── notify/                     # Shoutrrr notification dispatcher
│   │   ├── portscan/                   # On-demand TCP port scanner
│   │   ├── prometheus/                 # Prometheus /metrics exporter
│   │   ├── routines/                   # Periodic scan & history-trim loops
│   │   ├── secscan/                    # Risky-port and router UPnP security scanner
│   │   └── web/                        # Embedded SolidJS assets & Gin server
│   ├── configs/                        # systemd unit, OpenRC script, and install scripts
│   ├── docs/                           # Generated Swagger specs
│   └── .goreleaser.yaml                # GoReleaser linux binary + deb/rpm/apk definitions
├── docs/                               # API.md and VLAN_ARP_SCAN.md
├── Dockerfile                          # Multi-arch static Go + Alpine (arp-scan, tzdata) build
└── docker-compose.yml                  # Ready-to-edit host-network Compose file
```

</details>

---

## Credits &amp; License

- Inspired by [WatchYourLAN](https://github.com/aceberg/WatchYourLAN) (automatically uses `/data/WatchYourLAN` if `/data/lanlookout` does not exist yet).
- Licensed under the **MIT License** — see [LICENSE](LICENSE).
