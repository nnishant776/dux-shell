import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";
import test from "node:test";

const source = readFileSync(new URL("../Services/CombinedOutputService.qml", import.meta.url), "utf8");

function service(state = {}) {
    const context = vm.createContext({ members: [], nodeName: "dms_combined_output", running: true, streamNames: [], ...state });
    for (const match of source.matchAll(/^    function (\w+)\([^\n]*\{\n[\s\S]*?^    \}/gm))
        vm.runInContext(match[0], context);
    return context;
}

const headphones = "bluez_output.AA_BB_CC_DD_EE_FF.1";
const headphonesOtherProfile = "bluez_output.AA_BB_CC_DD_EE_FF.2";
const otherHeadphones = "bluez_output.11_22_33_44_55_66.1";
const speakers = "alsa_output.pci-0000_00_1f.3.analog-stereo";

test("a Bluetooth device stays selected when its output changes profile", () => {
    const svc = service({ members: [{ name: headphones }] });
    assert.equal(svc.isMember(headphonesOtherProfile), true);
    assert.equal(svc.isMember(otherHeadphones), false);
    assert.deepEqual(svc.toggledMembers(headphonesOtherProfile, "Headphones"), []);
});

test("toggling adds a device with its label and removes only that device", () => {
    const svc = service({ members: [{ name: headphones }] });
    assert.deepEqual(JSON.parse(JSON.stringify(svc.toggledMembers(speakers, "Speakers"))), [{ name: headphones }, { name: speakers, label: "Speakers" }]);
    svc.members = [{ name: headphones }, { name: speakers }];
    assert.deepEqual(JSON.parse(JSON.stringify(svc.toggledMembers(speakers, "Speakers"))), [{ name: headphones }]);
});

test("only the combined output's own streams are hidden from playback", () => {
    const svc = service();
    const cases = [
        [{ isStream: true, name: "output.dms_combined_output_" + speakers }, true],
        [{ isStream: true, name: "Firefox" }, false],
        [{ isStream: false, name: "output.dms_combined_output_" + speakers }, false],
        [{ isStream: true, name: "output.other_combine_" + speakers }, false]
    ];
    for (const [node, hidden] of cases)
        assert.equal(svc.isInternalStream(node), hidden, node.name);
});

test("a member plays while the module has a stream for one of its outputs", () => {
    const svc = service({ streamNames: ["output.dms_combined_output_" + headphones, "Firefox"] });
    assert.equal(svc.isPlaying(headphonesOtherProfile), true);
    assert.equal(svc.isPlaying(speakers), false);
    svc.running = false;
    assert.equal(svc.isPlaying(headphones), false);
});
