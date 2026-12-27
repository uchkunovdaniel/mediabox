#!/bin/bash
# Removes Media Box and brings back the normal sign-in. Chrome and other
# packages stay, and so do your settings in ~/.config/mediabox.
# install.sh --desktop-app uses --tv-only to undo just the TV set-up.
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo "Run it with sudo: sudo bash uninstall.sh" >&2; exit 1; }
prev=$(cat /usr/local/lib/mediabox/previous-dm 2>/dev/null || true)
if [ -n "$prev" ] && [ -x "/usr/sbin/$prev" ]; then
  echo "/usr/sbin/$prev" >/etc/X11/default-display-manager
  dpkg-reconfigure -f noninteractive "$prev"
fi
rm -f /usr/share/xsessions/mediabox.desktop \
  /etc/lightdm/lightdm.conf.d/90-mediabox.conf /etc/systemd/logind.conf.d/60-mediabox.conf \
  /usr/local/lib/mediabox/{session,tv-setup,rc.xml,previous-dm}
rmdir /usr/local/lib/mediabox 2>/dev/null || true
[ "${1:-}" != --tv-only ] || exit 0
rm -f /usr/local/bin/mediabox /usr/local/bin/mediabox-youtube /usr/local/bin/mediabox-setup \
  /etc/systemd/sleep.conf.d/60-mediabox.conf /etc/systemd/logind.conf.d/61-mediabox-awake.conf \
  /etc/systemd/system/mediabox-update.service /etc/polkit-1/rules.d/60-mediabox.rules \
  /etc/udev/rules.d/70-mediabox.rules /etc/modules-load.d/mediabox.conf \
  /usr/share/applications/mediabox.desktop /usr/share/icons/hicolor/scalable/apps/mediabox.svg
echo "Media Box is removed. Restart to finish."
