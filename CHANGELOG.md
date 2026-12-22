# Change Log
All notable changes to this project are documented in this file.

## [v0.2.0] - 2026-12-22
### Added
- Link devices: phones that change their private MAC address no longer have to show up as new devices. Hosts suggests likely matches (same announced name, or same model right after the old address went quiet), and a device page can link any two by hand. The linked device keeps its name, owner, tags and history. Nothing is linked automatically and every link can be undone
- Private MAC addresses are labelled on Hosts and on the device page
- API: `/api/links`, `/api/host/link/{id}/{into}`, `/api/host/unlink/{id}/{mac}`, `/api/host/nolink/{id}/{into}`; `/api/host/meta/{id}` also takes `name` and `known`
- Reorder people on Home with the arrow keys
- Settings lists the options set by environment variables, which win again after a restart
### Changed
- Themes and icons are built in, the UI loads nothing from a CDN. Themes that used Google Fonts now use their fallback font
- `TRIM_HIST` 0 keeps everything. An empty or invalid value in Settings keeps the old one; before, it became 0 and deleted all history, events and statistics
- The config file is readable only by the user LanLookout runs as (mode 0600)
- Go and npm packages updated
### Fixed
- Internet showed Online when checks were off or none had run yet
- Pages that failed to load looked like "no devices" or "nothing found"; they now say so
- "New today" and other dates follow the server's time zone
- Names with `/`, `?` or `#` were cut off, and typing a name on Hosts was interrupted by the refresh every minute
- History opened directly said "No hosts to show"
- "Send test notification" always said it was sent. It now shows the error
- A device that got another device's old IP took over its name and model
- Prometheus kept old series after a rename, IP change or delete; Home Assistant (MQTT) kept deleted devices
- A failed threat list download replaced the list and turned alerts off for a day; a new list URL applies at the next poll
- A failed speed test was repeated, with its 25 MB download, at every internet check
- DNS queries at the edge of two polls could be counted twice
- An unreachable InfluxDB or MQTT server no longer blocks the web UI, and is tried once per scan instead of once per device
- Adding a MAC address in capitals or with dashes made a duplicate. Editing or opening a device that doesn't exist gives an error, not an empty device
- Two scan restarts at the same moment could crash the app
- SQLite waits for a lock on every connection; indexes on history and DNS statistics
- `password=` in `PG_CONNECT` and tokens in URL parameters are masked in the API
- CSV export: a device name can't run as a spreadsheet formula
- Releases get their binaries and packages again

## [v0.1.9] - 2026-12-22
### Security
- Other websites could change or delete devices when LanLookout was opened over plain `http://` on a LAN address, where browsers don't send `Sec-Fetch-Site`. Such requests are now refused, also from other apps on the same machine. Scripts, curl and Home Assistant are not affected; a browser bookmark to an API address that changes something (e.g. `/api/wol/...`) no longer works over `http://`
- DNS rebinding: opening the UI on its own port with a public domain name now needs that name in the new `ALLOWED_HOSTS` setting. IP addresses, plain names, `.local`, `.lan` and similar work as before, and so does a reverse proxy on another port
- A saved DNS, MQTT or InfluxDB password is no longer sent to a new server when only the address is changed. Enter it again
### Fixed
- A failed `arp-scan` no longer marks every device offline and sends alerts. Devices on that interface keep their last state and the UI shows a warning
- An arp string without `-x` crashed the app on every start
- Switching to an empty PostgreSQL database in Settings works without a restart
### Added
- CI runs the tests and checks the committed web assets on every PR and before every image build

## [v0.1.8] - 2026-10-16
### Changed
- Home on phones: the four summary tiles sit in a 2×2 grid instead of one per row
- Home subtitle shortened to one line
### Added
- Reorder people on Home by dragging the grip or their circle (mouse or touch). The order is saved in the config (`MEMBER_ORDER`), so it is the same on every device; new members go last

## [v0.1.7] - 2026-10-16
### Fixed
- Release CI: the Umbrel app store PR step finds the app folder by its image, so the renamed `sarat-lan-look-out` folder no longer breaks it. This release carries the 0.1.6 changes to Umbrel

## [v0.1.6] - 2026-10-16
### Changed
- Home is now the start page (`/`); the hosts table moved to `/hosts`
- New Home layout: health tiles (devices online, offline, new today, internet), a Needs attention list, a card per person with Home/Away from their phone or watch, and Smart home as a compact list in columns
- Person cards open on click to list their devices with an online dot; cards with something offline start open
- Owner is never empty: it is `Shared` or a member. New devices start as `Shared` and existing empty owners are migrated
- Smart home card shows devices whose Owner is `Shared` (was: unowned devices of certain types). Unreviewed devices wait in Needs attention

## [v0.1.5] - 2026-10-15
### Added
- Household members: Owner on each device, Home page with a card per member and a shared Smart home card
- Pickers instead of typing: Owner dropdown, tag chips, interface checkboxes (new `/api/ifaces`)
- Online status chart on the Internet page
- Every release is tagged `vX.Y.Z` on GitHub and the Docker image gets the same tag
### Fixed
- `/home` returned 404

## [v0.1.0] - 2026-10-14
First LanLookout release.
### Added
- New responsive web UI (phone and desktop): Hosts, History, Internet, Security, Settings
- Device identification from mDNS/Bonjour, UPnP (SSDP) and DHCP: model, OS, services, type
- Internet health: latency, outage detection, public IP changes, speed tests
- Security check: risky open ports and router UPnP, with advice
- Per-device DNS from Pi-hole v6 / AdGuard Home, threat-list domain alerts
- Watch a device (offline / back online alerts), IP-change alerts, tags, device types
- Alert settings with quiet hours; Recent events list
- Home Assistant via MQTT discovery; DHCP leases as an extra device source
- CSV export, quick port scan, uptime %, Wake-on-LAN
### Security
- Cross-site browser requests to the API are refused; secrets are hidden in `/api/config`
