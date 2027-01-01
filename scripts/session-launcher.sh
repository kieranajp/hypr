#!/bin/bash
hdr_flag="${XDG_STATE_HOME:-$HOME/.local/state}/hypr/hdr" # read by monitors.lua

choice=$(printf "Work\nPlay\nHDR On\nHDR Off\nFix HDMI" | dms dmenu -p "Session")

case "$choice" in
    Work)
        vivaldi-stable & mailspring --password-store="gnome-libsecret" --ozone-platform=x11 & slack & obsidian &
        kitty --title "AWS Login" -e bash -c 'aws sso login --profile lifesum/sandbox && aws sso login --profile lifesum/prod' &
        ;;
    Play) steam & discord & ;;
    "HDR On")
        mkdir -p "${hdr_flag%/*}" && touch "$hdr_flag"
        hyprctl reload >/dev/null
        ~/.config/hypr/scripts/hdr-wallpaper.sh
        ;;
    "HDR Off")
        rm -f "$hdr_flag"
        hyprctl reload >/dev/null
        ~/.config/hypr/scripts/hdr-wallpaper.sh
        ;;
    "Fix HDMI")
        ~/.config/hypr/scripts/fix-hdmi.sh
        ;;
esac
