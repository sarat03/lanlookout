# Change Log
All notable changes to this project are documented in this file.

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
