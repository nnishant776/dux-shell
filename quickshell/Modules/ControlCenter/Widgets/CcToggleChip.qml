import QtQuick
import qs.Common
import qs.Modules.ControlCenter
import qs.DCommon.Widgets
import qs.Widgets

Rectangle {
    id: root

    property bool checked: false
    property string iconName: "add"
    property string label: ""

    signal toggled

    readonly property color contentColor: enabled ? (checked ? Theme.onSecondaryContainer : Theme.onSurfaceVariant) : Theme.onSurface_38
    readonly property real restRadius: Math.min(checked && Theme.shapeMorph ? Theme.cornerRadiusXL : Theme.cornerRadiusM, height / 2)

    height: Theme.buttonHeightXS
    width: height
    radius: layer.pressed && Theme.shapeMorph ? Math.min(Theme.cornerRadiusS, height / 2) : restRadius
    color: checked ? Theme.secondaryContainer : "transparent"
    border.width: checked ? 0 : Theme.outlineWidth
    border.color: Theme.outlineVariant
    activeFocusOnTab: enabled
    Accessible.role: Accessible.CheckBox
    Accessible.name: label
    Accessible.checked: checked

    Keys.onPressed: event => {
        if (!root.enabled)
            return;
        switch (event.key) {
        case Qt.Key_Space:
        case Qt.Key_Return:
        case Qt.Key_Enter:
            root.toggled();
            event.accepted = true;
            break;
        }
    }

    Behavior on radius {
        enabled: CcMetrics.animationsEnabled
        NumberAnimation {
            duration: Theme.expressiveDurations.expressiveFastSpatial
            easing.type: Easing.BezierSpline
            easing.bezierCurve: Theme.expressiveCurves.expressiveFastSpatial
        }
    }

    Behavior on color {
        enabled: CcMetrics.animationsEnabled
        ColorAnimation {
            duration: Theme.expressiveDurations.expressiveEffects
            easing.type: Easing.BezierSpline
            easing.bezierCurve: Theme.expressiveCurves.expressiveEffects
        }
    }

    FocusRing {}

    DIcon {
        anchors.centerIn: parent
        name: root.iconName
        size: Theme.chipIconSize
        color: root.contentColor
        filled: root.checked
    }

    StateLayer {
        id: layer
        disabled: !root.enabled
        stateColor: root.contentColor
        cornerRadius: root.radius
        tooltipText: root.label
        onClicked: root.toggled()
    }
}
