// The product this plugin is built for, for the Property Inspectors. This is
// the one inspector file that differs between lhm-streamdeck and
// hwinfo-streamdeck by design: the pages take their product texts from here.
// pi_utils.js puts them in place when a page loads, before and without a
// connection to the plugin, because the message below is shown exactly when
// the plugin or its sensor source does not answer.
var PRODUCT = {
  // The plugin UUID; the action UUIDs start with it.
  id: "com.moeilijk.lhm",
  // The sensor source as the user knows it.
  name: "Libre Hardware Monitor",
  // Heading above the sensor list.
  sensorsHeading: "Libre Hardware Monitor Sensors",
  // What an inspector shows when the sensor source does not answer, as the
  // html of its message block, per inspector.
  unavailable: {
    reading: "<summary>Unable To Communicate With Libre Hardware Monitor</summary><p> The plugin is unable to communicate with Libre Hardware Monitor </p><p>Make sure it's running and the remote web server is enabled</p><p>Quick setup checklist:</p><ol><li>Open Libre Hardware Monitor.</li><li>Go to <strong>Options -&gt; Remote Web Server</strong>.</li><li>Enable <strong>Active</strong>, set port to <strong>8085</strong>, and set <strong>Listen IP</strong> to <strong>0.0.0.0</strong> (recommended) or your local IP.</li><li>Select <strong>Run</strong> to start the server.</li></ol><p> Full setup details: <a class=\"info\" target=\"_blank\" href=\"https://github.com/moeilijk/lhm-streamdeck#libre-hardware-monitor-stream-deck-plugin\"> documentation </a></p>",
    composite: "<summary>Unable To Communicate With Libre Hardware Monitor</summary><p>The plugin is unable to communicate with Libre Hardware Monitor.</p><p>Make sure it's running and the remote web server is enabled on port 8085.</p>",
    derived: "<summary>Unable To Communicate With Libre Hardware Monitor</summary><p>The plugin is unable to communicate with Libre Hardware Monitor.</p><p>Make sure it's running and the remote web server is enabled on port 8085.</p>",
    dial: "<summary>Unable To Communicate With Libre Hardware Monitor</summary><p>Make sure Libre Hardware Monitor is running and its remote web server is enabled.</p>",
  },
  // The product's own styles, added to every inspector page.
  css: `
#lhmPort {
  -webkit-appearance: auto !important;
  appearance: auto !important;
}
#lhmPort::-webkit-inner-spin-button,
#lhmPort::-webkit-outer-spin-button {
  -webkit-appearance: auto !important;
  appearance: auto !important;
  opacity: 1;
  display: block;
  cursor: pointer;
}
`,
  // The product's part of the Settings inspector: its controls as html, the
  // text under Refresh Rate, and what it does with the messages of the plugin.
  // The functions it names are below; they use the helpers of settings_pi.js.
  settings: {
    // The label of the connection status.
    connectionLabelHtml: '<div class="sdpi-item-label">LHM Connection</div>',
    sourcesHtml: `
    <div class="sdpi-heading">Source Profiles</div>

    <div class="sdpi-item">
      <div class="sdpi-item-label">Profile</div>
      <select class="sdpi-item-value select" id="sourceProfileSelect"></select>
    </div>

    <div class="sdpi-item">
      <div class="sdpi-item-label"></div>
      <div class="sdpi-item-value" style="display:flex;gap:4px;">
        <button class="sdpi-item-value" id="addProfileBtn" onclick="addSourceProfile()">Add</button>
        <button class="sdpi-item-value" id="deleteProfileBtn" onclick="deleteSourceProfile()">Delete</button>
      </div>
    </div>

    <div class="sdpi-heading">LHM Connection</div>

    <div class="sdpi-item">
      <div class="sdpi-item-label">Name</div>
      <input type="text" class="sdpi-item-value" id="profileName" placeholder="Default" />
    </div>

    <div class="sdpi-item">
      <div class="sdpi-item-label">Host</div>
      <input type="text" class="sdpi-item-value" id="lhmHost" value="127.0.0.1" placeholder="127.0.0.1" />
    </div>

    <div class="sdpi-item">
      <div class="sdpi-item-label">Port</div>
      <input type="number" class="sdpi-item-value" id="lhmPort" value="8085" min="1" max="65535" placeholder="8085" />
    </div>

    <div class="sdpi-item">
      <div class="sdpi-item-label">Default Source</div>
      <select class="sdpi-item-value select" id="defaultProfileSelect"></select>
    </div>
`,
    refreshHelpHtml: `
        <p>Match this with <strong>LHM -&gt; Options -&gt; Update Interval</strong> for smooth graphs.</p>
        <p>The plugin does not change the LHM update interval automatically.</p>
`,
    onGlobalSettings: function (settings) {
      if (Array.isArray(settings.sourceProfiles)) {
        sourceProfiles = settings.sourceProfiles;
        defaultProfileId = settings.defaultSourceProfileId || "";
        if (!selectedProfileId) {
          selectedProfileId = defaultProfileId;
        }
        rebuildProfileDropdowns();
        applySelectedProfileToUI();
      }
    },
    onStatus: function (payload) {
      if (Array.isArray(payload.sourceProfiles)) {
        sourceProfiles = payload.sourceProfiles;
        defaultProfileId = payload.defaultSourceProfileId || "";
        if (payload.selectedSourceProfileId) {
          selectedProfileId = payload.selectedSourceProfileId;
        }
        rebuildProfileDropdowns();
        applySelectedProfileToUI();
      }
    },
    bind: function () {
      bindSourceProfileControls();
    },
  },
};

// The source profiles of the Settings inspector. These functions run on the
// Settings page only, after settings_pi.js has loaded: byId, sendJson,
// sdkContext, applyInputValue, action and websocket are its helpers.
var sourceProfiles = [];
var selectedProfileId = "";
var defaultProfileId = "";

if (typeof window !== "undefined") {
  window.addSourceProfile = addSourceProfile;
  window.deleteSourceProfile = deleteSourceProfile;
}

function rebuildProfileDropdowns() {
  var sel = byId("sourceProfileSelect");
  var def = byId("defaultProfileSelect");
  if (!sel || !def) return;
  sel.innerHTML = "";
  def.innerHTML = "";
  for (var i = 0; i < sourceProfiles.length; i++) {
    var p = sourceProfiles[i];
    var o1 = document.createElement("option");
    o1.value = p.id;
    o1.textContent = p.name || p.id;
    if (p.id === selectedProfileId) o1.selected = true;
    sel.appendChild(o1);
    var o2 = document.createElement("option");
    o2.value = p.id;
    o2.textContent = p.name || p.id;
    if (p.id === defaultProfileId) o2.selected = true;
    def.appendChild(o2);
  }
  var deleteBtn = byId("deleteProfileBtn");
  if (deleteBtn) {
    deleteBtn.disabled = sourceProfiles.length <= 1 || selectedProfileId === defaultProfileId;
  }
}

function applySelectedProfileToUI() {
  for (var i = 0; i < sourceProfiles.length; i++) {
    if (sourceProfiles[i].id === selectedProfileId) {
      var nameEl = byId("profileName");
      var hostEl = byId("lhmHost");
      var portEl = byId("lhmPort");
      applyInputValue(nameEl, sourceProfiles[i].name || "");
      applyInputValue(hostEl, sourceProfiles[i].host || "127.0.0.1");
      applyInputValue(portEl, sourceProfiles[i].port || 8085);
      return;
    }
  }
}

function addSourceProfile() {
  sendJson({
    action: action,
    event: "sendToPlugin",
    context: sdkContext(),
    payload: { addSourceProfile: true }
  });
}

function deleteSourceProfile() {
  if (!selectedProfileId || selectedProfileId === defaultProfileId) return;
  sendJson({
    action: action,
    event: "sendToPlugin",
    context: sdkContext(),
    payload: { deleteSourceProfile: selectedProfileId }
  });
}

function saveSourceProfile() {
  if (!selectedProfileId) return;
  var nameEl = byId("profileName");
  var hostEl = byId("lhmHost");
  var portEl = byId("lhmPort");
  var name = nameEl ? nameEl.value.trim() : "";
  var host = hostEl ? hostEl.value.trim() : "127.0.0.1";
  var port = portEl ? parseInt(portEl.value, 10) : 8085;
  if (!name) name = "Source";
  if (!host) host = "127.0.0.1";
  if (isNaN(port) || port < 1 || port > 65535) port = 8085;
  sendJson({
    action: action,
    event: "sendToPlugin",
    context: sdkContext(),
    payload: { setSourceProfile: { id: selectedProfileId, name: name, host: host, port: port } }
  });
}

function sendLhmEndpoint() {
  if (!websocket || websocket.readyState !== 1) {
    return;
  }
  var hostEl = byId("lhmHost");
  var portEl = byId("lhmPort");
  if (!hostEl || !portEl) {
    return;
  }
  var host = hostEl.value.trim();
  if (!host) {
    host = "127.0.0.1";
    hostEl.value = host;
  }
  var port = parseInt(portEl.value, 10);
  if (isNaN(port) || port < 1 || port > 65535) {
    port = 8085;
    portEl.value = port;
  }

  // The plugin writes the complete global settings. Stream Deck replaces the
  // stored global settings on every setGlobalSettings, so the Property
  // Inspector never writes them itself.
  sendJson({
    action: action,
    event: "sendToPlugin",
    context: sdkContext(),
    payload: {
      setLhmEndpoint: { host: host, port: port }
    }
  });
}

function bindSourceProfileControls() {
  var profileSelEl = byId("sourceProfileSelect");
  if (profileSelEl) {
    profileSelEl.addEventListener("change", function(e) {
      selectedProfileId = e.target.value;
      applySelectedProfileToUI();
      rebuildProfileDropdowns();
      sendJson({
        action: action,
        event: "sendToPlugin",
        context: sdkContext(),
        payload: { setSelectedSourceProfile: selectedProfileId }
      });
    });
  }

  var defaultSelEl = byId("defaultProfileSelect");
  if (defaultSelEl) {
    defaultSelEl.addEventListener("change", function(e) {
      defaultProfileId = e.target.value;
      sendJson({
        action: action,
        event: "sendToPlugin",
        context: sdkContext(),
        payload: { setDefaultSourceProfile: defaultProfileId }
      });
      rebuildProfileDropdowns();
    });
  }

  var profileNameEl = byId("profileName");
  if (profileNameEl) {
    profileNameEl.addEventListener("change", saveSourceProfile);
  }

  var hostEl = byId("lhmHost");
  var portEl = byId("lhmPort");
  if (hostEl) {
    hostEl.addEventListener("change", saveSourceProfile);
  }
  if (portEl) {
    portEl.addEventListener("change", saveSourceProfile);
  }
}
