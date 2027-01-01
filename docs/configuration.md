# Configuration and credentials

This fork is Wi-Fi-only. UCI section `openwrt-presence-agent.main` is authoritative
on OpenWrt. The init script converts each option to an explicit daemon argument.

| Option | Default | Bounds and meaning |
|---|---:|---|
| `enabled` | `1` | Start this instance. |
| `listen_address` | `127.0.0.1` | Literal IPv4 or IPv6 address. |
| `port` | `8787` | `1`–`65535`. |
| `mdns` | `1` | Advertise the API over mDNS/DNS-SD on `mdns_interface`. Disabled when `listen_address` is loopback. The binary default is off; the shipped OpenWrt package enables it. |
| `mdns_interface` | `br-lan` | Interface joined for mDNS. Its first IPv4 address is advertised when `listen_address` is a wildcard address. An IPv6-only listener is not advertised. |
| `token_file` | `/etc/openwrt-presence-agent/token` | Absolute credential path. |
| `agent_id_file` | `/etc/openwrt-presence-agent/agent-id` | Absolute stable-ID path. |
| `ubus_path` | `/bin/ubus` | Absolute path to the local ubus client. |
| `hostapd_socket` | `/var/run/hostapd/global` | Absolute path to the hostapd global control socket. |\n| `dhcp_leases_file` | `/tmp/dhcp.leases` | Absolute dnsmasq lease-file path used only for hostname/IP metadata. A missing file is valid on a secondary AP. |\n| `dhcp_refresh_interval` | `30s` | `1s`–`1h`. Refreshes DHCP metadata independently of Wi-Fi discovery and presence reconciliation. |
| `discovery_interval` | `10s` | At least one second. |
| `command_timeout` | `5s` | At least one second. |
| `max_command_output` | `1048576` | 4 KiB–16 MiB. |
| `max_event_bytes` | `65536` | 1 KiB–1 MiB. |
| `max_clients` | `512` | `1`–`100000`. |
| `max_http_connections` | `16` | `1`–`4096`. |
| `provider_queue_size` | `256` | `1`–`65536` observations. |
| `max_stream_clients` | `4` | `1`–`1024`. |
| `stream_queue_size` | `64` | `1`–`4096` events per stream. |
| `log_level` | `info` | `error`, `warn`, `info`, or `debug`. |
| `reconnect_grace` | `0s` | Keep a client present for this long after its last connection is lost while waiting for a quick reconnection. `0` (default) is immediate and literal. When enabled it must be `1s`–`10m`.

Invalid values stop startup with a clear error. The listener deliberately does
not derive or guess a LAN address: ambiguous automatic binding falls back to
loopback through the packaged default.

The agent observes Wi-Fi association only. It dynamically discovers all
`hostapd.*` ubus objects, obtains authoritative `get_clients` snapshots, and
subscribes to the hostapd global control socket for association events. It does
not read DHCP leases, inspect Linux neighbor tables, send ARP probes, or track
Ethernet clients.

## Reconnect grace

By default a client that loses its last known connection is reported
immediately (`unknown` until an authoritative snapshot confirms `absent`).
Phones and roaming clients are sometimes kicked off a radio by a timeout,
roaming decision, or driver retry limit and rejoin within a second or two.
Setting `reconnect_grace` keeps such a client `present` for the configured
window after its last connection is lost while checking for that fast
reconnection:

- A Wi-Fi disassociation, or an authoritative Wi-Fi snapshot that would remove
  the last live connection, starts the window instead of an immediate
  departure.
- If the client reconnects before the window expires, no departure is ever
  announced: the flap is absorbed. If the window expires without a
  reconnection, the departure is announced once (reason
  `reconnect_grace_expired`) with the same eventual state as the immediate
  path.
- A provider becoming unavailable is stream-integrity loss, not a client
  departure, and is never delayed.

The mechanism is vendor-neutral: it does not parse vendor log messages and
works on any OpenWrt router regardless of radio driver. Because authoritative
snapshots already confirm absence, the window is best kept short (a few
seconds), matching how quickly phones normally rejoin. Diagnostics report the
current number of clients in the window as `pending_departures`.

## Token handling

Read the token only into a trusted client:

```sh
ssh root@ROUTER 'cat /etc/openwrt-presence-agent/token'
```

Bearer authentication without TLS can be observed by another system able to
capture traffic on the same segment. Keep the API on a trusted management LAN,
use an existing authenticated reverse proxy for TLS, or access the loopback
listener through an SSH tunnel. CORS is not enabled.

To rotate the token without overlap, write a new Base64 encoding of 32 random
bytes to a temporary file, set mode `0600`, atomically replace the configured
token file, and reload the service. Existing WebSocket connections end during
reload. The daemon rejects token files accessible by users outside the owner and
group; the packaged file is owner-only.

Diagnostics report bounds, listeners, provider health, counts, and memory. They
never include the token, authorization headers, environment, router
configuration, or wireless credentials.
