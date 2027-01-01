#!/bin/bash
# Match the DP-3 wallpaper to the HDR switch in monitors.lua. With HDR on, if
# DMS is showing <name>-SDR.png and <name>-HDR-PQ.png exists next to it, draw
# the HDR one on top. DMS itself is left alone. See tools/hdr-wallpaper.
output=DP-3
bin="$HOME/.local/bin/hdr-wallpaper"

pkill -x hdr-wallpaper
grep -q '^local hdr = true' "$HOME/.config/hypr/monitors.lua" || exit 0

[ -x "$bin" ] || (cd "$HOME/.config/hypr/tools/hdr-wallpaper" && go build -o "$bin" .) || exit 1

# At login DMS may not be answering yet.
for _ in {1..30}; do
    sdr=$(dms ipc call wallpaper getFor "$output" 2>/dev/null)
    [[ $sdr == /* ]] && break
    sleep 1
done

hdr="${sdr%-SDR.png}-HDR-PQ.png"
[[ $sdr == *-SDR.png && -f $hdr ]] || exit 0
setsid -f "$bin" -output "$output" "$hdr" >/dev/null 2>&1
