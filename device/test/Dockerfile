# Debian trixie with the same systemd (257) as Raspberry Pi OS trixie, for device/test/run.sh.
FROM debian:trixie-slim
RUN apt-get update \
 && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
      systemd systemd-sysv dbus shellcheck e2fsprogs util-linux mount procps kmod python3-minimal \
      network-manager polkitd \
 && rm -rf /var/lib/apt/lists/*
