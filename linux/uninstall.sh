#!/bin/bash
# Removes Media Box and brings back the normal sign-in. Chrome and other
# packages stay, and so do your settings in ~/.config/mediabox.
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo "Run it with sudo: sudo bash uninstall.sh" >&2; exit 1; }
rm -f /usr/local/bin/mediabox /usr/local/bin/mediabox-youtube /usr/share/xsessions/mediabox.desktop \
  /etc/lightdm/lightdm.conf.d/90-mediabox.conf /etc/systemd/logind.conf.d/60-mediabox.conf \
  /usr/local/lib/mediabox/{session,tv-setup,rc.xml}
rmdir /usr/local/lib/mediabox 2>/dev/null || true
echo "Media Box is removed. Restart to finish."
