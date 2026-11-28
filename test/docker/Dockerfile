# Disposable systemd-enabled test image for the Bluefire lifecycle harness.
# Run with: --cgroupns=private --cap-add SYS_ADMIN --cap-add NET_ADMIN --tmpfs /run --tmpfs /run/lock --tmpfs /tmp
# The image has no desktop, so the display-manager config files that desktop checks edit
# are created empty; everything else is the stock distribution.
# (not --privileged: /proc/sys stays read-only, so tests cannot change the host's kernel settings)
ARG BASE=ubuntu:22.04
FROM ${BASE}
ENV DEBIAN_FRONTEND=noninteractive container=docker
RUN apt-get update && apt-get install -y --no-install-recommends \
      systemd systemd-sysv dbus sudo passwd adduser openssh-server ufw cron procps iproute2 libpam-pwquality ca-certificates dconf-cli dconf-service \
    && rm -f /usr/sbin/policy-rc.d \
    && (systemctl mask systemd-resolved.service systemd-networkd.service getty@.service console-getty.service systemd-logind.service || true) \
    && touch /etc/bluefire-practice-vm \
    && mkdir -p /etc/lightdm /etc/X11 && ( [ -e /etc/X11/default-display-manager ] || echo /usr/sbin/lightdm > /etc/X11/default-display-manager ) \
    && ( [ -e /etc/lightdm/lightdm.conf ] || printf '[Seat:*]\n' > /etc/lightdm/lightdm.conf ) \
    && printf '#!/bin/sh\nmount -o remount,rw /sys/fs/cgroup 2>/dev/null\nexec /sbin/init "$@"\n' > /bf-init && chmod +x /bf-init
STOPSIGNAL SIGRTMIN+3
CMD ["/bf-init"]
