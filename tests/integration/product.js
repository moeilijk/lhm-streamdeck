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

module.exports = {
  MOCK_PORT, MOCK_HOST,
  prepareSource,
  mockSet, mockReset, mockSource, mockReadings, mockResetMinMax,
};
