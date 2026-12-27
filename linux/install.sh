#!/bin/bash
# Turns Debian 13 (64-bit) into a Media Box. Works with the Xfce and GNOME desktops.
#   sudo bash install.sh                     install, and start it at power-on
#   sudo bash install.sh --no-autologin      install, but choose "Media Box" at sign-in
#   sudo bash install.sh --desktop-app       install as a normal app; the laptop starts as usual
#   sudo bash install.sh --with-youtube-tv   also install VacuumTube, YouTube's TV interface
#   sudo bash install.sh --stay-awake        never sleep, even with the lid closed (--allow-sleep undoes it)
set -euo pipefail
cd "$(dirname "${BASH_SOURCE[0]}")"

autologin=1 youtube=0 desktop=0 awake=
for a in "$@"; do
  case $a in
    --no-autologin) autologin=0 ;;
    --desktop-app) desktop=1 ;;
    --with-youtube-tv) youtube=1 ;;
    --stay-awake) awake=1 ;;
    --allow-sleep) awake=0 ;;
    *) echo "Unknown option: $a" >&2; exit 2 ;;
  esac
done
die() { echo "Stopped: $*" >&2; exit 1; }
# need installs the packages that are missing, so an update has nothing to wait for.
refreshed=
refresh() { [ -n "$refreshed" ] || { apt-get update -q && refreshed=1; }; }
need() {
  local p missing=()
  for p in "$@"; do
    [ "$(dpkg-query -W -f '${db:Status-Status}' "$p" 2>/dev/null)" = installed ] || missing+=("$p")
  done
  [ ${#missing[@]} -gt 0 ] || return 0
  refresh && apt-get install -y -q --no-install-recommends "${missing[@]}"
}
step() { printf '\n==> %s\n' "$*"; }

[ "$(id -u)" = 0 ] || die "run it with sudo: sudo bash install.sh"
user=${SUDO_USER:-}
{ [ -n "$user" ] && [ "$user" != root ]; } || die "run it with sudo from your normal account, not as root"
command -v apt-get >/dev/null || die "this needs Debian, or a system based on it"
[ "$(dpkg --print-architecture)" = amd64 ] || die "Google Chrome needs a 64-bit Intel or AMD processor"
dm=$(cat /etc/X11/default-display-manager 2>/dev/null || true)

# Secure downloads fail when the clock is wrong, as it often is when an old laptop's battery is worn out.
clock_error() { # how many seconds this clock is off, going by Debian's server; 0 if it can't be asked
  local there
  there=$(timeout 10 bash -c 'exec 3<>/dev/tcp/deb.debian.org/80
    printf "HEAD / HTTP/1.1\r\nHost: deb.debian.org\r\nConnection: close\r\n\r\n" >&3
    tr -d "\r" <&3 | sed -n "s/^[Dd]ate: //p"' 2>/dev/null) || true
  there=$(date -d "${there:-x}" +%s 2>/dev/null) || { echo 0; return; }
  echo $(($(date +%s) - there)) | tr -d -
}
if [ "$(clock_error)" -gt 120 ]; then
  step "Correcting the clock"
  timedatectl set-ntp true 2>/dev/null || true
  for _ in 1 2 3 4 5 6; do [ "$(clock_error)" -gt 120 ] || break; sleep 3; done
  [ "$(clock_error)" -le 120 ] || die "this laptop's clock is wrong: $(date '+%-d %B %Y, %H:%M'). Set it with the correct date and time, for example
  sudo date -s \"2026-12-31 18:30\"
then run the installer again"
fi

step "Installing the basics"
export DEBIAN_FRONTEND=noninteractive
tv=()
[ "$desktop" = 1 ] || tv=(xserver-xorg xinit x11-xserver-utils openbox lightdm lightdm-gtk-greeter unclutter
  pulseaudio-utils pavucontrol dbus-user-session xterm)
need fonts-inter fonts-noto-core curl ca-certificates xdotool polkitd "${tv[@]}"
# Keep the clock right from now on, unless something already does.
if [ "$(timedatectl show -p CanNTP --value 2>/dev/null)" = no ]; then
  need systemd-timesyncd && timedatectl set-ntp true || true
fi
# Keep the sound system that is there; only add one to a bare install.
if [ "$desktop" = 0 ] && ! command -v pipewire >/dev/null && ! command -v pulseaudio >/dev/null; then
  need pipewire pipewire-pulse pipewire-alsa wireplumber
fi

if ! command -v google-chrome-stable >/dev/null; then
  step "Installing Google Chrome (needed for Netflix and other protected video)"
  refresh
  tmp=$(mktemp -d)
  trap 'rm -rf "$tmp"' EXIT
  curl -fL --retry 3 -o "$tmp/chrome.deb" https://dl.google.com/linux/direct/google-chrome-stable_current_amd64.deb
  chmod 755 "$tmp"
  apt-get install -y -q "$tmp/chrome.deb"
fi

if [ "$desktop" = 0 ] && [ -n "$dm" ] && [ "$(basename "$dm")" != lightdm ]; then
  step "Switching the sign-in screen from $(basename "$dm") to LightDM"
  echo /usr/sbin/lightdm >/etc/X11/default-display-manager
  dpkg-reconfigure -f noninteractive lightdm # points systemd at the choice above
  [ "$(basename "$(readlink /etc/systemd/system/display-manager.service)")" = lightdm.service ] || die "could not switch the sign-in screen to LightDM"
  install -d /usr/local/lib/mediabox
  basename "$dm" >/usr/local/lib/mediabox/previous-dm # uninstall.sh switches back
fi

step "Letting the phone remote type and point"
# Whoever is signed in at the laptop may create a virtual keyboard and mouse.
install -d /etc/udev/rules.d /etc/modules-load.d
echo 'KERNEL=="uinput", SUBSYSTEM=="misc", OPTIONS+="static_node=uinput", TAG+="uaccess"' >/etc/udev/rules.d/70-mediabox.rules
echo uinput >/etc/modules-load.d/mediabox.conf
modprobe uinput 2>/dev/null || true
if udevadm control --reload 2>/dev/null; then udevadm trigger --action=change /sys/class/misc/uinput 2>/dev/null || true; fi

step "Installing Media Box"
install -m 755 mediabox mediabox-setup /usr/local/bin/
# Software Update in the menu may start this one job, and nothing else, without a password.
install -d /etc/systemd/system /etc/polkit-1/rules.d
cat >/etc/systemd/system/mediabox-update.service <<EOF
[Unit]
Description=Update Media Box
[Service]
Type=oneshot
Environment=SUDO_USER=$user HOME=/root
ExecStart=/usr/local/bin/mediabox-setup --update
StandardOutput=truncate:/run/mediabox-update.log
StandardError=inherit
EOF
allow='action.id == "org.freedesktop.systemd1.manage-units" && action.lookup("unit") == "mediabox-update.service" && action.lookup("verb") == "start"'
# The TV version also needs to save Wi-Fi networks for the whole laptop, so they work at start-up.
[ "$desktop" = 1 ] || allow="($allow) || action.id == \"org.freedesktop.NetworkManager.settings.modify.system\""
printf 'polkit.addRule(function(action, subject) {\n  if (subject.user == "%s" && (%s)) return polkit.Result.YES;\n});\n' \
  "$user" "$allow" >/etc/polkit-1/rules.d/60-mediabox.rules
systemctl daemon-reload 2>/dev/null || true
menu=/usr/share/applications/mediabox.desktop icons=/usr/share/icons/hicolor
if [ "$desktop" = 1 ]; then
  # Undo the TV set-up if this laptop had it.
  if [ -e /usr/share/xsessions/mediabox.desktop ]; then bash uninstall.sh --tv-only; fi
  install -D -m 644 mediabox-app.desktop "$menu"
  install -D -m 644 mediabox.svg "$icons/scalable/apps/mediabox.svg"
  if command -v gtk-update-icon-cache >/dev/null; then gtk-update-icon-cache -q -f -t "$icons" || true; fi
else
  rm -f "$menu" "$icons/scalable/apps/mediabox.svg"
  install -d /usr/local/lib/mediabox /usr/share/xsessions
  install -m 755 session tv-setup /usr/local/lib/mediabox/
  install -m 644 rc.xml /usr/local/lib/mediabox/
  install -m 644 mediabox.desktop /usr/share/xsessions/mediabox.desktop
fi

if [ "$youtube" = 1 ]; then
  step "Installing VacuumTube"
  # An extra: if it fails, the rest is still set up.
  if command -v flatpak >/dev/null && flatpak info rocks.shy.VacuumTube >/dev/null 2>&1; then
    install -m 755 mediabox-youtube /usr/local/bin/mediabox-youtube
  elif refresh && apt-get install -y -q flatpak &&
    flatpak remote-add --if-not-exists flathub https://dl.flathub.org/repo/flathub.flatpakrepo &&
    flatpak install -y --noninteractive flathub rocks.shy.VacuumTube; then
    install -m 755 mediabox-youtube /usr/local/bin/mediabox-youtube
  else
    youtube=failed
  fi
fi
youtube_note() {
  [ "$youtube" = failed ] || return 0
  echo "VacuumTube could not be installed; the message above says why. Everything else is ready."
  echo "To try again, run the installer again with the same options."
}

# Without either option, an earlier choice stays.
sleep_conf=/etc/systemd/sleep.conf.d/60-mediabox.conf lid_conf=/etc/systemd/logind.conf.d/61-mediabox-awake.conf
xfce_lid() { # Xfce handles the lid itself unless told to leave it to the system
  command -v xfconf-query >/dev/null || return 0
  sudo -u "$user" env "DBUS_SESSION_BUS_ADDRESS=unix:path=/run/user/$(id -u "$user")/bus" \
    xfconf-query -c xfce4-power-manager -p /xfce4-power-manager/logind-handle-lid-switch "$@" 2>/dev/null || true
}
if [ "$awake" = 1 ]; then
  step "Turning off sleep"
  install -d /etc/systemd/sleep.conf.d /etc/systemd/logind.conf.d
  printf '[Sleep]\nAllowSuspend=no\nAllowHibernation=no\nAllowSuspendThenHibernate=no\nAllowHybridSleep=no\n' >"$sleep_conf"
  printf '[Login]\nHandleLidSwitch=ignore\nHandleLidSwitchExternalPower=ignore\nHandleLidSwitchDocked=ignore\nIdleAction=ignore\n' >"$lid_conf"
  xfce_lid -n -t bool -s true
elif [ "$awake" = 0 ]; then
  step "Allowing sleep again"
  rm -f "$sleep_conf" "$lid_conf"
  xfce_lid -r
fi
[ -z "$awake" ] || systemctl reload systemd-logind 2>/dev/null || true # otherwise it counts after a restart

if [ "$desktop" = 1 ]; then
  step "Done"
  youtube_note
  echo "Open Media Box from your app menu. The laptop starts as usual."
  exit 0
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

# Wi-Fi passwords kept in the desktop's keyring can't be read in the Media Box session.
private_wifi() {
  local id type flags
  nmcli -t -f UUID,TYPE connection show 2>/dev/null | while IFS=: read -r id type; do
    [ "$type" = 802-11-wireless ] || continue
    flags=$(nmcli -g 802-11-wireless-security.psk-flags connection show "$id" </dev/null 2>/dev/null) || continue
    if [ -n "$flags" ] && [ "${flags%% *}" != 0 ]; then
      nmcli -g connection.id connection show "$id" </dev/null
    fi
  done
}
wifi_private=$(private_wifi) || true

step "Done"
youtube_note
if [ -n "$wifi_private" ]; then
  command -v nm-connection-editor >/dev/null || { refresh && apt-get install -y -q nm-connection-editor; } >/dev/null 2>&1 ||
    apt-get install -y -q network-manager-gnome >/dev/null 2>&1 || true
  echo "IMPORTANT: these Wi-Fi passwords are saved only for your desktop, so Media Box would be offline:"
  printf '  %s\n' "$wifi_private"
  echo "Before restarting, open Advanced Network Configuration, choose the network, then Wi-Fi Security."
  echo "Click the icon inside the password box and pick \"Store the password for all users\"."
fi
echo "Restart the laptop to start your Media Box: sudo reboot"
