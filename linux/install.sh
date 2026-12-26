#!/bin/bash
# Turns Linux Mint, Debian or Ubuntu (64-bit) into a Media Box.
#   sudo bash install.sh                     install, and start it at power-on
#   sudo bash install.sh --no-autologin      install, but choose "Media Box" at sign-in
#   sudo bash install.sh --with-youtube-tv   also install VacuumTube, YouTube's TV interface
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

autologin=1 youtube=0
for a in "$@"; do
  case $a in
    --no-autologin) autologin=0 ;;
    --with-youtube-tv) youtube=1 ;;
    *) echo "Unknown option: $a" >&2; exit 2 ;;
  esac
done
die() { echo "Stopped: $*" >&2; exit 1; }
step() { printf '\n==> %s\n' "$*"; }

[ "$(id -u)" = 0 ] || die "run it with sudo: sudo bash install.sh"
user=${SUDO_USER:-}
{ [ -n "$user" ] && [ "$user" != root ]; } || die "run it with sudo from your normal account, not as root"
command -v apt-get >/dev/null || die "this needs Linux Mint, Debian or Ubuntu"
[ "$(dpkg --print-architecture)" = amd64 ] || die "Google Chrome needs a 64-bit Intel or AMD processor"
dm=$(cat /etc/X11/default-display-manager 2>/dev/null || true)
case $dm in
  ''|*/lightdm) ;;
  *) die "this system signs in with $(basename "$dm"). Use Linux Mint Xfce or a minimal Debian, which use LightDM" ;;
esac

step "Installing the basics"
export DEBIAN_FRONTEND=noninteractive
apt-get update -q
apt-get install -y -q --no-install-recommends \
  xserver-xorg xinit x11-xserver-utils openbox lightdm lightdm-gtk-greeter unclutter \
  pulseaudio-utils pavucontrol fonts-inter fonts-noto-core curl ca-certificates polkitd dbus-user-session
# Keep the sound system that is there; only add one to a bare install.
if ! command -v pipewire >/dev/null && ! command -v pulseaudio >/dev/null; then
  apt-get install -y -q --no-install-recommends pipewire pipewire-pulse pipewire-alsa wireplumber
fi

if ! command -v google-chrome-stable >/dev/null; then
  step "Installing Google Chrome (needed for Netflix and other protected video)"
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  curl -fL --retry 3 -o "$tmp/chrome.deb" https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb
  chmod 755 "$tmp"
  apt-get install -y -q "$tmp/chrome.deb"
fi

step "Installing Media Box"
install -m 755 mediabox /usr/local/bin/mediabox
install -d /usr/local/lib/mediabox /usr/share/xsessions
install -m 755 session tv-setup /usr/local/lib/mediabox/
install -m 644 rc.xml /usr/local/lib/mediabox/
install -m 644 mediabox.desktop /usr/share/xsessions/mediabox.desktop

if [ "$youtube" = 1 ]; then
  step "Installing VacuumTube"
  apt-get install -y -q flatpak
  flatpak remote-add --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo
  flatpak install -y --noninteractive flathub rocks.shy.VacuumTube
  install -m 755 mediabox-youtube /usr/local/bin/mediabox-youtube
fi

step "Keeping it running with the lid closed"
install -d /etc/systemd/logind.conf.d
printf '[Login]\nHandleLidSwitch=ignore\nHandleLidSwitchExternalPower=ignore\nHandleLidSwitchDocked=ignore\n' \
  >/etc/systemd/logind.conf.d/60-mediabox.conf

install -d /etc/lightdm/lightdm.conf.d
if [ "$autologin" = 1 ]; then
  printf '[Seat:*]\nautologin-user=%s\nautologin-user-timeout=0\nautologin-session=mediabox\n' "$user" \
    >/etc/lightdm/lightdm.conf.d/90-mediabox.conf
else
  rm -f /etc/lightdm/lightdm.conf.d/90-mediabox.conf
fi

step "Done"
echo "Restart the laptop to start your Media Box: sudo reboot"
