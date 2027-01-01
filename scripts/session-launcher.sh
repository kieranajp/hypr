#!/bin/bash
conf="$HOME/.config/hypr/monitors.lua"

choice=$(printf "Work\nPlay\nHDR On\nHDR Off\nFix HDMI" | dms dmenu -p "Session")

case "$choice" in
    Work)
        vivaldi-stable & mailspring --password-store="gnome-libsecret" --ozone-platform=x11 & slack & obsidian &
        kitty --title "AWS Login" -e bash -c 'aws sso login --profile lifesum/sandbox && aws sso login --profile lifesum/prod' &
        ;;
    Play) steam & discord & ;;
    "HDR On")
        sed -i -E 's/^local hdr = .*/local hdr = true/' "$conf"
        hyprctl reload >/dev/null
        ~/.config/hypr/scripts/hdr-wallpaper.sh
        ;;
    "HDR Off")
        sed -i -E 's/^local hdr = .*/local hdr = false/' "$conf"
        hyprctl reload >/dev/null
        ~/.config/hypr/scripts/hdr-wallpaper.sh
        ;;
    "Fix HDMI")
        ~/.config/hypr/scripts/fix-hdmi.sh
        ;;
esac
