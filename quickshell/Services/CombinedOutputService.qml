pragma Singleton
pragma ComponentBehavior: Bound

import QtQuick
import Quickshell
import qs.Common
import qs.Services

Singleton {
    id: root

    readonly property bool available: DMSService.isConnected && DMSService.capabilities.includes("audio")

    property bool enabled: false
    property var members: []
    property bool running: false
    property string nodeName: "dms_combined_output"
    property string error: ""
    property bool busy: false

    readonly property var streamNames: AudioService.pipewireNodes.filter(node => node?.isStream).map(node => node.name ?? "")
    readonly property var deviceNames: AudioService.allNodes.filter(node => node?.audio && node.isSink && !node.isStream).map(node => node.name ?? "")
    readonly property int playingCount: members.filter(member => isPlaying(member.name)).length
    readonly property var disconnectedMembers: members.filter(member => !deviceNames.some(name => memberKey(name) === memberKey(member.name)))

    Component.onCompleted: refresh()

    Connections {
        target: DMSService

        function onCapabilitiesReceived() {
            root.refresh();
        }

        function onConnectionStateChanged() {
            if (DMSService.isConnected)
                root.refresh();
        }

        function onAudioStateUpdate(data) {
            root.applyState(data);
        }
    }

    function refresh() {
        if (!available)
            return;
        DMSService.addSubscription("audio");
        DMSService.sendRequest("audio.getState", null, response => applyState(response?.result));
    }

    function applyState(audioState) {
        const state = audioState?.combinedOutput;
        if (!state)
            return;
        enabled = state.enabled === true;
        members = state.members ?? [];
        running = state.running === true;
        nodeName = state.nodeName || nodeName;
        error = state.error ?? "";
    }

    // The node name of a Bluetooth output ends in a profile index that changes between connections.
    function memberKey(name) {
        const match = /^bluez_output\.([0-9A-F]{2}(?:_[0-9A-F]{2}){5})\./.exec(name ?? "");
        return match ? "bluez:" + match[1] : (name ?? "");
    }

    function isMember(name) {
        const key = memberKey(name);
        return members.some(member => memberKey(member.name) === key);
    }

    function toggledMembers(name, label) {
        const key = memberKey(name);
        if (isMember(name))
            return members.filter(member => memberKey(member.name) !== key);
        return members.concat([{
                "name": name,
                "label": label
            }]);
    }

    function isInternalStream(node) {
        return !!node?.isStream && (node.name ?? "").startsWith("output." + nodeName + "_");
    }

    // The module names each stream "output.<combined node>_<device node>".
    function isPlaying(name) {
        if (!running)
            return false;
        const prefix = "output." + nodeName + "_";
        const key = memberKey(name);
        return streamNames.some(stream => stream.startsWith(prefix) && memberKey(stream.slice(prefix.length)) === key);
    }

    function memberNote(name) {
        if (!isMember(name))
            return "";
        if (!enabled)
            return I18n.tr("In combined output (off)", "audio output row note: device is selected but the combined output is off");
        if (isPlaying(name))
            return I18n.tr("In combined output", "audio output row note: device plays the combined output");
        return I18n.tr("Joining combined output", "audio output row note: device selected, not linked yet");
    }

    function summary() {
        if (members.length === 0)
            return I18n.tr("Choose devices with their speaker button", "combined output hint when no device is selected");
        if (!enabled)
            return I18n.tr("%1 devices selected", "combined output status while off").arg(members.length);
        return I18n.tr("Playing on %1 of %2 devices", "combined output status").arg(playingCount).arg(members.length);
    }

    function toggleMember(node) {
        if (!available || busy || !node?.name || node.name === nodeName)
            return;
        send("audio.combinedOutput.setMembers", {
            "members": toggledMembers(node.name, AudioService.displayName(node))
        });
    }

    function setEnabled(enabled) {
        if (!available || busy)
            return;
        send("audio.combinedOutput.setEnabled", {
            "enabled": enabled
        });
    }

    function send(method, params) {
        busy = true;
        DMSService.sendRequest(method, params, response => {
            busy = false;
            if (response?.error) {
                ToastService.showError(I18n.tr("Combined output"), response.error);
                return;
            }
            applyState(response?.result);
        });
    }
}
