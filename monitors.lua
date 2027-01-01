------------------
---- MONITORS ----
------------------

-- See https://wiki.hypr.land/Configuring/Basics/Monitors/

-- HDR is on when this file exists. session-launcher.sh creates and removes it;
-- it lives outside the repo so toggling doesn't dirty the tree.
local flag = io.open((os.getenv("XDG_STATE_HOME") or os.getenv("HOME") .. "/.local/state") .. "/hypr/hdr")
local hdr = flag ~= nil
if flag then flag:close() end

hl.monitor({
    output        = "DP-3",
    mode          = "3840x2160@240.0",
    position      = "0x0",
    scale         = 2,
    transform     = 0,
    bitdepth      = 10,
    sdrbrightness = 1.2,
    cm            = hdr and "hdr" or nil,
})

hl.monitor({
    output   = "HDMI-A-1",
    mode     = "3840x2160@60.0",
    position = "1920x0",
    scale    = 2.5,
})

hl.config({
    xwayland = {
        force_zero_scaling = true,
    },

    render = {
        direct_scanout    = 2,
        cm_auto_hdr       = 1,
        send_content_type = true,
    },
})
