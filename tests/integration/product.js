'use strict';
// The product's side of the integration tests: the mock sensor source of
// this plugin and how a test points the plugin at it. This is the one file in
// tests/integration that differs between lhm-streamdeck and hwinfo-streamdeck
// by design; the suites use these names and know nothing else of the source.
//
//   MOCK_PORT, MOCK_HOST          where the mock listens
//   prepareSource(wsPort, ctx)    makes the mock the source the plugin reads
//   mockSet(path, value)          sets one reading
//   mockReset()                   puts every reading back
//   mockSource(available)         takes the source away or brings it back
//   mockReadings()                min, value and max of every reading, by path
//   mockResetMinMax(path)         narrows the recorded range to the current value
//   settingsStatusProblem(payload) what is wrong with the product's part of the
//                                 status a Settings inspector gets, or ''
//   productGlobalSettings(gs)     { settings, summary, problem }: what the
//                                 product stores in the global settings, in
//                                 a few words, and why it is no starting
//                                 point for a test ('' when it is)
//   mockRecordRange(path, min, max, pollMs)  the source reports this recorded range
//   resetOnPressTests(t)          the tests of "Reset on press" for this source
const http = require('http');
const PRODUCT = require('../../scripts/product-env');
const { connectPI, waitForMessage, sendToPlugin, sleep } = require('./helpers');

// ── Mock sensor server ───────────────────────────────────────────────────────
// 9997 deliberately avoids :9999, which the mock-bridge of hwinfo-streamdeck
// claims inside the same DeckBridge instance.
const MOCK_PORT = 9997;

// Since #77 the Linux plugin polls every source profile over HTTP (the old
// localhost→hwmon shadow path is gone), so the mock profile deliberately uses
// 127.0.0.1: the suite then also proves the new localhost routing end-to-end.
const MOCK_HOST = process.env.MOCK_SENSOR_HOST || '127.0.0.1';

function mockSet(path, value) {
  return new Promise((resolve, reject) => {
    const data = JSON.stringify({ path, value });
    const req = http.request({ host: '127.0.0.1', port: MOCK_PORT, path: '/set', method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(data) }
    }, res => {
      let out = '';
      res.on('data', c => out += c);
      res.on('end', () => resolve(JSON.parse(out)));
    });
    req.on('error', reject);
    req.write(data);
    req.end();
  });
}

function mockReset() {
  return new Promise((resolve, reject) => {
    const req = http.request({ host: '127.0.0.1', port: MOCK_PORT, path: '/reset', method: 'POST' },
      res => { res.resume(); res.on('end', resolve); });
    req.on('error', reject);
    req.end();
  });
}

// Takes the mock source away or brings it back.
function mockSource(available) {
  return new Promise((resolve, reject) => {
    const data = JSON.stringify({ available });
    const req = http.request({ host: '127.0.0.1', port: MOCK_PORT, path: '/source', method: 'POST',
      headers: { 'Content-Type': 'application/json', 'Content-Length': Buffer.byteLength(data) }
    }, res => {
      res.resume();
      res.on('end', () => res.statusCode === 200 ? resolve() : reject(new Error('mock /source ' + res.statusCode)));
    });
    req.on('error', reject);
    req.write(data);
    req.end();
  });
}

// Min/Value/Max of every mock reading, straight from the source the plugin polls.
function mockReadings() {
  return new Promise((resolve, reject) => {
    http.get({ host: '127.0.0.1', port: MOCK_PORT, path: '/data.json' }, res => {
      let out = '';
      res.on('data', c => out += c);
      res.on('end', () => {
        const found = {};
        const walk = n => {
          if (n.SensorId) found[n.SensorId] = { min: parseFloat(n.Min), value: parseFloat(n.Value), max: parseFloat(n.Max) };
          (n.Children || []).forEach(walk);
        };
        walk(JSON.parse(out));
        resolve(found);
      });
    }).on('error', reject);
  });
}

// Narrows the range the source recorded for one reading to its current value.
function mockResetMinMax(path) {
  return new Promise((resolve, reject) => {
    const req = http.request({ host: '127.0.0.1', port: MOCK_PORT, method: 'POST', path: '/Sensor?action=ResetMinMax&id=' + encodeURIComponent(path) }, res => { res.resume(); res.on('end', resolve); });
    req.on('error', reject);
    req.end();
  });
}

// ── Setup: the mock is the source the plugin reads ────────────────────────────
// prepareSource makes the mock sensor server the default source profile, through
// the Settings inspector of a settings tile.
async function prepareSource(wsPort, settingsContext) {
  const SETTINGS_ACTION = PRODUCT.action("settings");

  // Connect as PI to settings tile
  const { ws, payload } = await connectPI(wsPort, settingsContext, SETTINGS_ACTION);

  // Check if mock profile already exists
  const existingProfiles = payload.sourceProfiles || [];
  const existing = existingProfiles.find(p => p.host === MOCK_HOST && p.port === MOCK_PORT);
  if (existing) {
    // Make it default
    sendToPlugin(ws, settingsContext, SETTINGS_ACTION, { setDefaultSourceProfile: existing.id });
    await sleep(500);
    ws.close();
    return existing.id;
  }

  // Add new source profile
  sendToPlugin(ws, settingsContext, SETTINGS_ACTION, { addSourceProfile: true });

  // Wait for settingsConnected with updated profiles
  const newPayload = await waitForMessage(ws, msg => {
    if (msg.event !== 'sendToPropertyInspector') return undefined;
    const profiles = msg.payload?.sourceProfiles;
    if (profiles && profiles.length > existingProfiles.length) return profiles;
  });

  const newProfile = newPayload.find(p => !existingProfiles.find(e => e.id === p.id));
  if (!newProfile) { ws.close(); throw new Error('new profile not found'); }

  // Update host/port
  sendToPlugin(ws, settingsContext, SETTINGS_ACTION, {
    setSourceProfile: { id: newProfile.id, name: 'Mock Sensor', host: MOCK_HOST, port: MOCK_PORT }
  });
  await sleep(300);

  // Set as default
  sendToPlugin(ws, settingsContext, SETTINGS_ACTION, { setDefaultSourceProfile: newProfile.id });
  await sleep(500);
  ws.close();
  return newProfile.id;
}

// ── The status of a settings tile ─────────────────────────────────────────────
// Libre Hardware Monitor adds its source profiles to the status.
function settingsStatusProblem(payload) {
  if (!Array.isArray(payload.sourceProfiles)) {
    return `sourceProfiles missing: ${JSON.stringify(payload.sourceProfiles)}`;
  }
  return '';
}

// ── The recorded range of a reading ───────────────────────────────────────────
// mockRecordRange makes the source report min..max as the recorded range of
// a reading: the mock server records what it is given, so the range is
// narrowed to the current value and then widened.
async function mockRecordRange(path, min, max, pollMs) {
  await mockResetMinMax(path);
  await mockSet(path, min);
  await sleep(pollMs * 2);
  await mockSet(path, max);
  await sleep(pollMs * 2);
}

// ── Reset on press ────────────────────────────────────────────────────────────
// Libre Hardware Monitor can reset the MIN/MAX of a sensor, so "Reset on
// press" is offered and a key press resets the selected sensor. t holds the
// tile and the helpers of test-reading-options.js.
async function resetOnPressTests(t) {
  const { wsPort, piPort, ctx, keyIndex, action, pollMs, resetPath, otherPath,
    pass, fail, connectPI, getTileSettings, setOption, graphLevels, pressKey } = t;

  // ── TEST 1: option is off by default, a key press changes nothing ───────────
  console.log('\n[test 1] default: a key press does not reset MIN/MAX');
  let s = await getTileSettings(wsPort, ctx, action);
  if (s.resetMinMaxOnPress) fail('test 1 — resetMinMaxOnPress is on for a new tile');
  {
    const { ws, payload } = await connectPI(wsPort, ctx, action);
    ws.close();
    if (payload.resetSupported === true) pass('test 1 — the inspector payload says the source can reset MIN/MAX');
    else fail(`test 1 — resetSupported is ${JSON.stringify(payload.resetSupported)}, expected true`);
  }
  const before = await mockReadings();
  const histBefore = await graphLevels(piPort, keyIndex);
  await pressKey(piPort, keyIndex);
  await sleep(pollMs * 3);
  let now = await mockReadings();
  if (now[resetPath].min === before[resetPath].min && now[resetPath].max === before[resetPath].max) {
    pass(`test 1 — source keeps its range ${before[resetPath].min}..${before[resetPath].max} with the option off`);
  } else {
    fail(`test 1 — source range changed with the option off: ${JSON.stringify(now[resetPath])}`);
  }
  const histStill = await graphLevels(piPort, keyIndex);
  if (histBefore.levels >= 2 && histStill.levels >= 2) {
    pass(`test 1 — the key keeps its graph history (${histStill.levels} levels) with the option off`);
  } else {
    fail(`test 1 — expected a graph with history before and after the press, got ${histBefore.levels} and ${histStill.levels} levels`);
  }

  // ── TEST 2: option persists ─────────────────────────────────────────────────
  console.log('\n[test 2] the option is stored on the tile');
  await setOption(wsPort, ctx, 'resetMinMaxOnPress', true);
  s = await getTileSettings(wsPort, ctx, action);
  if (s.resetMinMaxOnPress === true) pass('test 2 — resetMinMaxOnPress=true persisted');
  else fail(`test 2 — resetMinMaxOnPress not persisted: ${JSON.stringify(s.resetMinMaxOnPress)}`);

  // ── TEST 3: key press resets the selected sensor only ───────────────────────
  console.log('\n[test 3] key press resets MIN/MAX of the selected sensor');
  const histFull = await graphLevels(piPort, keyIndex);
  await pressKey(piPort, keyIndex);
  await sleep(pollMs * 2 + 500);
  now = await mockReadings();
  const r = now[resetPath];
  if (r.min === r.value && r.max === r.value) pass(`test 3 — source MIN/MAX collapsed to the current value (${r.value})`);
  else fail(`test 3 — source MIN/MAX not reset: ${JSON.stringify(r)}`);
  const o = now[otherPath];
  if (o.min === before[otherPath].min && o.max === before[otherPath].max) pass('test 3 — another sensor keeps its MIN/MAX');
  else fail(`test 3 — another sensor changed: ${JSON.stringify(o)}`);

  // ── TEST 4: the rendered key lost its history ───────────────────────────────
  console.log('\n[test 4] the key image starts a fresh graph');
  const histAfter = await graphLevels(piPort, keyIndex);
  if (histFull.levels >= 2 && histAfter.levels === 1 && histAfter.columns === histAfter.width) {
    pass(`test 4 — graph history cleared on the key (${histFull.levels} levels before, flat after)`);
  } else {
    fail(`test 4 — graph history not cleared: ${histFull.levels} levels before, ${histAfter.levels} after`);
  }
  await mockSet(resetPath, 85);
  await sleep(pollMs * 4);
  const histLater = await graphLevels(piPort, keyIndex);
  if (histLater.levels >= 2) pass(`test 4 — the graph records again after the reset (${histLater.levels} levels)`);
  else fail(`test 4 — the graph stopped after the reset (${histLater.levels} levels)`);
}

// ── The global settings ───────────────────────────────────────────────────────
// Libre Hardware Monitor stores its source profiles and which one is the
// default. A test that checks they are kept needs more than the one profile
// every installation starts with.
function productGlobalSettings(gs) {
  const profiles = Array.isArray(gs.sourceProfiles) ? gs.sourceProfiles : [];
  return {
    settings: { sourceProfiles: gs.sourceProfiles, defaultSourceProfileId: gs.defaultSourceProfileId },
    summary: `${profiles.length} profiles`,
    problem: profiles.length < 2 ? 'expected at least 2 source profiles' : '',
  };
}

module.exports = {
  MOCK_PORT, MOCK_HOST,
  prepareSource, settingsStatusProblem, productGlobalSettings,
  mockRecordRange, resetOnPressTests,
  mockSet, mockReset, mockSource, mockReadings, mockResetMinMax,
};
