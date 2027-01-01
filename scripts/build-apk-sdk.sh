#!/bin/sh
set -eu

cd /builder

if [ ! -d scripts ]; then
	bash setup.sh
fi

sed \
	-e 's,https://git.openwrt.org/feed/,https://github.com/openwrt/,' \
	-e 's,https://git.openwrt.org/openwrt/,https://github.com/openwrt/,' \
	-e 's,https://git.openwrt.org/project/,https://github.com/openwrt/,' \
	feeds.conf.default > feeds.conf
echo "src-link presence /feed" >> feeds.conf

./scripts/feeds update -a
make defconfig
./scripts/feeds install -p presence -f openwrt-presence-agent
make package/openwrt-presence-agent/download V=s
make package/openwrt-presence-agent/check V=s
make package/openwrt-presence-agent/compile V=s -j "$(nproc)"

find bin -type f -name 'openwrt-presence-agent*.apk' -exec cp {} /artifacts/ \;
test -n "$(find /artifacts -maxdepth 1 -type f -name 'openwrt-presence-agent*.apk' -print -quit)"
