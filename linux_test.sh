#!/bin/bash
# Checks how tv-setup reads screen and sound information.
source "$(dirname "$0")/linux/tv-setup"
ok() { [ "$1" = "$2" ] && echo "ok   $3" || { echo "FAIL $3: got '$1', want '$2'"; bad=1; }; }
both='eDP-1 connected primary 1366x768+0+0
   1366x768 60.00*+
HDMI-1 connected 3840x2160+0+0
   3840x2160 30.00*+
   1920x1080 60.00
DP-1 disconnected'
ok "$(pick_outputs <<<"$both")" "HDMI-1 eDP-1" "TV and laptop screen"
ok "$(pick_outputs <<<"${both%%HDMI*}")" "- eDP-1" "laptop screen only"
has_1080p HDMI-1 <<<"$both"; ok $? 0 "TV offers 1080p"
has_1080p eDP-1 <<<"$both"; ok $? 1 "laptop screen does not"
cards='	Name: alsa_card.pci-0000_00_1f.3
		output:analog-stereo+input:analog-stereo: Analog (sinks: 1, sources: 1, priority: 6565, available: yes)
		output:hdmi-stereo: Digital Stereo (HDMI) Output (sinks: 1, sources: 0, priority: 5900, available: no)
		output:hdmi-stereo-extra1+input:analog-stereo: HDMI 2 + mic (sinks: 1, sources: 1, priority: 5765, available: yes)
		output:hdmi-stereo-extra1: Digital Stereo (HDMI 2) Output (sinks: 1, sources: 0, priority: 5700, available: yes)'
ok "$(pick_hdmi <<<"$cards")" "alsa_card.pci-0000_00_1f.3 output:hdmi-stereo-extra1" "HDMI sound"
exit ${bad:-0}
