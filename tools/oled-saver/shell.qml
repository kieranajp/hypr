// OLED screensaver: an aurora on the AORUS (DP-3) only, on the overlay layer
// so it covers the bar without touching workspaces. The Z27 keeps playing.
//
// hypridle starts it (`qs -p <this dir> -n -d`) and kills it on resume.
// It also quits on its own on a keypress, since it holds the keyboard.

import QtQuick
import Quickshell
import Quickshell.Wayland

ShellRoot {
    PanelWindow {
        id: win

        readonly property string output: "DP-3"

        screen: Quickshell.screens.find(s => s.name === output) ?? null
        // Never fall back to another monitor.
        Component.onCompleted: if (!screen) Qt.quit()

        anchors { top: true; bottom: true; left: true; right: true }
        exclusionMode: ExclusionMode.Ignore
        WlrLayershell.layer: WlrLayer.Overlay
        WlrLayershell.namespace: "oled-saver"
        WlrLayershell.keyboardFocus: WlrKeyboardFocus.Exclusive
        color: "black"

        Item {
            anchors.fill: parent
            focus: true
            opacity: 0
            Keys.onPressed: Qt.quit()

            NumberAnimation on opacity { to: 1; duration: 5000; easing.type: Easing.InOutSine }

            ShaderEffect {
                id: fx
                anchors.fill: parent

                property real time: 0
                property vector2d resolution: Qt.vector2d(width, height)
                fragmentShader: Qt.resolvedUrl("aurora.frag.qsb")

                // Soft image: render at half the panel's pixels and upscale.
                layer.enabled: true
                layer.smooth: true
                readonly property real dpr: win.screen?.devicePixelRatio ?? 1
                layer.textureSize: Qt.size(width * dpr / 2, height * dpr / 2)
            }

            // Stars at full resolution so they stay pin-sharp; additive.
            ShaderEffect {
                anchors.fill: parent
                property real time: fx.time
                property vector2d resolution: fx.resolution
                fragmentShader: Qt.resolvedUrl("stars.frag.qsb")
            }

            // ~60fps is plenty for something this slow; no need to chase 240Hz.
            Timer {
                readonly property double start: Date.now()
                interval: 16
                running: true
                repeat: true
                onTriggered: fx.time = (Date.now() - start) / 1000
            }

            MouseArea {
                anchors.fill: parent
                hoverEnabled: true
                cursorShape: Qt.BlankCursor
            }
        }
    }
}
