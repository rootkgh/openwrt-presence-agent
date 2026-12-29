# Installation and lifecycle

> [!WARNING]
> This Wi-Fi-only fork does not yet publish a tested release package. Do not install
> packages from the upstream project release page; those binaries include the
> wired provider and are not builds of this fork. Wait for a fork-specific package
> built and tested for the exact router firmware and architecture.

The intended installation unit is a native OpenWrt package: `.apk` on OpenWrt
25.12 and newer, or `.ipk` on OpenWrt 24.10 and older. This fork has not yet
published a release package.

| Installation path | When it applies |
|---|---|
| Fork release package asset | A published fork asset matches the router target. No fork release is published yet. |
| OpenWrt package feed | The firmware's configured feed already provides `openwrt-presence-agent` at the intended version. Availability in a feed is not implied by a release. |
| Upstream vendor `.ipk` | Not compatible with this Wi-Fi-only fork. Do not use it. |

## Choose and verify a package

Check the OpenWrt version and package architecture:

```sh
cat /etc/openwrt_release
apk --print-arch                 # OpenWrt 25.12+
opkg print-architecture          # OpenWrt 24.10 and older
```

When a fork-specific release is published, download its matching package and
SHA-256 value from the [fork Releases page](https://github.com/rootkgh/openwrt-presence-agent/releases).
The package target must match the router firmware; a similar router model name
is not sufficient. Do not substitute an upstream release package.

From the directory containing the downloads, calculate the package checksum:

```sh
sha256sum openwrt-presence-agent-VERSION-RELEASE-ARCH.apk
```

Compare the complete result with the SHA-256 value published for that exact
release asset. Do not continue if they differ.

SDK releases use the OpenWrt package name and architecture for each release, for
example `openwrt-presence-agent-0.3.1-r1-aarch64_cortex-a53.apk` or
`openwrt-presence-agent_0.3.1-r1_mipsel_24kc.ipk`. The additional
`aarch64_cortex-a53_neon-vfpv4` `.ipk` is the vendor build for the
hardware-tested GL.iNet Flint 3 firmware and does not belong on a standard
OpenWrt release.

## Install directly

Copy the verified package to temporary storage on the router, install that
exact local file, and start the service:

```sh
scp openwrt-presence-agent_VERSION-RELEASE_ARCH.apk root@ROUTER:/tmp/
ssh root@ROUTER
apk add --allow-untrusted /tmp/openwrt-presence-agent_VERSION-RELEASE_ARCH.apk
/etc/init.d/openwrt-presence-agent enable
/etc/init.d/openwrt-presence-agent start
```

On OpenWrt 24.10 or older, transfer the matching `.ipk` and use
`opkg install /tmp/PACKAGE.ipk` instead. `--allow-untrusted` permits a directly
downloaded package whose published SHA-256 value you have verified; it does not
disable signature checks for configured feeds.

Using `/tmp` avoids an unnecessary persistent write for the transferred
package. After a successful installation, it may be removed from `/tmp`; the
installed service is unaffected.

The package generates `/etc/openwrt-presence-agent/token` with 256 random bits
and mode `0600`. The daemon creates a stable random `agent-id` alongside it.
Both files and `/etc/config/openwrt-presence-agent` are preserved as
configuration during upgrades.

## First run

The package is installed and the service is running. These steps connect Home
Assistant on another host.

### 1. Set the router's LAN address

The listener defaults to `127.0.0.1` so a new installation accepts connections
only from the router itself. Setting a LAN address exposes the bearer-protected
API to every host that can reach that address in the LAN firewall zone.

```sh
uci set openwrt-presence-agent.main.listen_address='192.168.1.1'
uci commit openwrt-presence-agent
/etc/init.d/openwrt-presence-agent reload
```

Substitute the literal address assigned to the router's trusted LAN interface
for `192.168.1.1`. OpenWrt's default LAN input policy already permits
connections to this address, and the package adds no firewall rule. Do not use
a WAN address. Wildcard addresses are accepted only when configured explicitly
and are not recommended. The API is plain HTTP, so keep the listener on a
trusted management network or place it behind a TLS reverse proxy; see
[configuration and credentials](configuration.md).

### 2. Retrieve the token

```sh
ssh root@ROUTER openwrt-presence-agent show-token
```

The command prints only the token, so the output can be pasted directly into
the Home Assistant form. If the subcommand is not available on the installed
version, read the same file:

```sh
ssh root@ROUTER 'cat /etc/openwrt-presence-agent/token'
```

Both paths read `/etc/openwrt-presence-agent/token`. If the service was
configured with a different `token_file`, pass that path to `show-token` with
`--token-file`, or substitute it in the `cat` command.

### 3. Add the integration in Home Assistant

Install the
[OpenWrt Presence integration](https://github.com/theoabw/ha-openwrt-presence),
then add it and enter:

- **Host**: the router LAN address set in step 1.
- **Port**: `8787`, unless `port` was changed in UCI.
- **Token**: the value printed in step 2.

## Verify first access

If the integration cannot connect, check the service on the router:

```sh
/etc/init.d/openwrt-presence-agent status
logread -e openwrt-presence-agent
```

In the router shell, request service health using the LAN address set during
setup:

```sh
OBSERVER_TOKEN="$(openwrt-presence-agent show-token)"
wget -qO- \
  --header="Authorization: Bearer ${OBSERVER_TOKEN}" \
  http://192.168.1.1:8787/v1/health
unset OBSERVER_TOKEN
```

Do not paste the token into issue reports or logs. If this request succeeds and
Home Assistant still cannot connect, confirm that the entry uses the same host
and port and that the Home Assistant host can reach the LAN address.

## Upgrade, rollback, and removal

Upgrade by verifying and copying the new release package as above, then
installing its explicit local path:

```sh
apk add --allow-untrusted /tmp/openwrt-presence-agent-VERSION-RELEASE-ARCH.apk
```

Use `opkg install /tmp/PACKAGE.ipk` on 24.10 and older. Feed installation is
secondary and should be used only when a trusted, current feed explicitly
provides the intended version.

Stopping and restarting creates a new stream epoch and a new internally
consistent initial stream snapshot. Provider reconciliation establishes
authoritative Wi-Fi state after startup. Provider failures are retried inside
the daemon; `procd` applies a bounded respawn policy if the whole process fails.
UCI changes restart the service through a reload trigger.

Normal package removal follows OpenWrt conffile policy and preserves modified
configuration:

```sh
apk del openwrt-presence-agent
```

Use `opkg remove openwrt-presence-agent` on 24.10 and older. Before rollback,
download and verify the exact previous package, copy it to `/tmp`, and install
its explicit filename with the applicable package manager. Then check the
service status and `/v1/health` as above. Configuration options in the current
MVP are backward-compatible within the `0.1.x` line.

Removal may preserve `/etc/config/openwrt-presence-agent` and the credentials
under `/etc/openwrt-presence-agent`. To purge them, first remove the package,
confirm that `/etc/openwrt-presence-agent` is the intended directory, and then
delete those files manually. This permanently removes the bearer token and
stable agent identity.
