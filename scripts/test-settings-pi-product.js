"use strict";
// The cases of scripts/test-settings-pi.js that belong to this product: the
// source profiles and the endpoint of Libre Hardware Monitor.

function elements(FakeElement) {
  return {
    sourceProfileSelect: new FakeElement(),
    defaultProfileSelect: new FakeElement(),
    deleteProfileBtn: new FakeElement(),
    profileName: new FakeElement(),
    lhmHost: new FakeElement({ value: "127.0.0.1" }),
    lhmPort: new FakeElement({ value: "8085" }),
  };
}

function testLhmEndpointGoesThroughPlugin({ loadSandbox, assert, PRODUCT }) {
  const { sandbox, elements, sent } = loadSandbox();
  sandbox.context = "ctx-settings";
  sandbox.uuid = "ctx-fallback";
  elements.lhmHost.value = "192.168.1.20";
  elements.lhmPort.value = "8086";
  sandbox.sendLhmEndpoint();

  assert(!sent.some((m) => m.event === "setGlobalSettings"), "PI must not write global settings itself");
  const msgs = sent.filter((m) => m.event === "sendToPlugin" && m.payload && m.payload.setLhmEndpoint);
  assert(msgs.length === 1, "expected one setLhmEndpoint message");
  assert(msgs[0].payload.setLhmEndpoint.host === "192.168.1.20" && msgs[0].payload.setLhmEndpoint.port === 8086, "endpoint payload mismatch");
}

function testFocusedProfileInputIsNotOverwritten({ loadSandbox, assert, PRODUCT }) {
  const { sandbox, elements } = loadSandbox();
  sandbox.sourceProfiles = [
    { id: "source-1", name: "Primary", host: "10.0.0.1", port: 9000 },
  ];
  sandbox.selectedProfileId = "source-1";

  elements.profileName.value = "Primary";
  elements.lhmHost.value = "editing-host";
  elements.lhmPort.value = "8085";
  sandbox.document.activeElement = elements.lhmHost;

  sandbox.applySelectedProfileToUI();

  assert(elements.profileName.value === "Primary", "name should still sync when not focused");
  assert(elements.lhmHost.value === "editing-host", "focused host input should not be overwritten");
  assert(elements.lhmPort.value === "9000", "port should sync when not focused");
}

// The plugin names the profile the Settings tile shows in every full status.
// After Add that is the new profile and after Delete the default: the
// inspector follows, select and fields.
function testStatusMovesTheInspectorToTheSelectedProfile({ loadSandbox, assert, PRODUCT }) {
  const ws = { readyState: 1, send() {}, onopen: null, onmessage: null };
  const { sandbox, elements } = loadSandbox({ mockSocket: ws });
  sandbox.connectElgatoStreamDeckSocket("12345", "uuid-x", "registerPropertyInspector", "{}", JSON.stringify({
    action: PRODUCT.action("settings"),
    context: "ctx-x",
  }));
  const status = (payload) => ws.onmessage({ data: JSON.stringify({ event: "sendToPropertyInspector", payload }) });
  const first = { id: "default", name: "This PC", host: "127.0.0.1", port: 8085 };
  const added = { id: "source_1", name: "New Source", host: "127.0.0.1", port: 8085 };

  status({ sourceProfiles: [first], defaultSourceProfileId: "default", selectedSourceProfileId: "default" });
  assert(sandbox.selectedProfileId === "default" && elements.profileName.value === "This PC", "the inspector starts on the default profile");

  // After Add.
  status({ sourceProfiles: [first, added], defaultSourceProfileId: "default", selectedSourceProfileId: "source_1" });
  assert(sandbox.selectedProfileId === "source_1", "after Add the inspector shows the new profile");
  assert(elements.profileName.value === "New Source", "after Add the name field holds the new profile");
  const picked = elements.sourceProfileSelect.children.filter((o) => o.selected).map((o) => o.value).join(",");
  assert(picked === "source_1", "after Add the Profile select is on the new profile, got " + picked);
  assert(elements.deleteProfileBtn.disabled === false, "the new profile can be deleted");

  // After Delete.
  status({ sourceProfiles: [first], defaultSourceProfileId: "default", selectedSourceProfileId: "default" });
  assert(sandbox.selectedProfileId === "default", "after Delete the inspector is back on the default");
  assert(elements.profileName.value === "This PC", "after Delete the name field holds the default profile");
  assert(elements.deleteProfileBtn.disabled === true, "the default profile cannot be deleted");
}

module.exports = {
  elements,
  tests: [
    testLhmEndpointGoesThroughPlugin,
    testFocusedProfileInputIsNotOverwritten,
    testStatusMovesTheInspectorToTheSelectedProfile,
  ],
};
