# OpenDeck from its own .deb on an Arch-based system, for scripts/opendeck-check.sh.
# CachyOS is what the report of issue #74 came from.
FROM cachyos/cachyos:latest
ARG OPENDECK_VERSION
# The install scripts of pacman cannot isolate the network inside a build.
RUN sed -i 's/^\[options\]$/[options]\nDisableSandbox/' /etc/pacman.conf \
 && pacman -Sy --noconfirm --needed archlinux-keyring cachyos-keyring \
 && pacman -Syu --noconfirm --needed gtk3 webkit2gtk-4.1 libayatana-appindicator \
      xorg-server-xvfb dbus libarchive curl procps-ng \
 && yes | pacman -Scc >/dev/null
RUN test -n "$OPENDECK_VERSION" \
 && curl -fsSL -o /tmp/opendeck.deb \
      "https://github.com/nekename/OpenDeck/releases/download/v${OPENDECK_VERSION}/opendeck_${OPENDECK_VERSION}_amd64.deb" \
 && mkdir -p /opt/opendeck /tmp/deb && cd /tmp/deb && bsdtar -xf /tmp/opendeck.deb \
 && bsdtar -xf data.tar.* -C /opt/opendeck \
 && test -x /opt/opendeck/usr/bin/opendeck \
 && echo "$OPENDECK_VERSION" > /opt/opendeck/VERSION \
 && rm -rf /tmp/deb /tmp/opendeck.deb
COPY in-container.sh /opt/opendeck-check.sh
ENTRYPOINT ["/bin/sh", "/opt/opendeck-check.sh"]
