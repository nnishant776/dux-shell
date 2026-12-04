import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import vm from "node:vm";
import test from "node:test";

const source = readFileSync(new URL("../Services/PluginService.qml", import.meta.url), "utf8");
const isHiddenAudioStream = source.match(/^    function isHiddenAudioStream\([^\n]*\{\n[\s\S]*?^    \}/m)[0];

function serviceWith(extensions) {
    const warnings = [];
    const context = vm.createContext({ audioOutputExtensions: extensions, log: { warn: (...args) => warnings.push(args) } });
    vm.runInContext(isHiddenAudioStream, context);
    return { hidden: node => context.isHiddenAudioStream(node), warnings };
}

const combined = { pluginId: "combined", hideStream: node => node.name.startsWith("output.combined_") };
const broken = { pluginId: "broken", hideStream: () => { throw new Error("boom"); } };

test("a stream is hidden when any audio output extension hides it", () => {
    const cases = [
        { extensions: [], name: "output.combined_speakers", hidden: false },
        { extensions: [combined], name: "output.combined_speakers", hidden: true },
        { extensions: [combined], name: "firefox", hidden: false },
        { extensions: [{ pluginId: "plain", hideStream: null }, combined], name: "output.combined_speakers", hidden: true }
    ];
    for (const { extensions, name, hidden } of cases)
        assert.equal(serviceWith(extensions).hidden({ name }), hidden, `${extensions.map(e => e.pluginId)} / ${name}`);
});

test("an extension whose hideStream throws is skipped, not fatal for the playback list", () => {
    const service = serviceWith([broken, combined]);
    assert.equal(service.hidden({ name: "output.combined_speakers" }), true);
    assert.equal(service.hidden({ name: "firefox" }), false);
    assert.equal(service.warnings.length, 2);
});
