'use strict';
// Source profiles tests: add, update host/port, set default, remove, and what
// a tile sees of them: the source list, the catalog per source and "Tile
// source".
//
// Key indices 9 and 31.

const {
  pass, fail, summary, sleep,
  waitForDeckBridge, connectPI, waitForMessage, sendToPlugin,
  createSlot, deleteSlot, sdpi, getSlotSettings,
  readGlobalSettings,
} = require('./helpers');
const { prepareSource, mockReset } = require('./product');
const PRODUCT = require("../../scripts/product-env");

const SETTINGS_ACTION = PRODUCT.action("settings");
const READING_ACTION = PRODUCT.action("reading");
const DIAL_ACTION = PRODUCT.action("dial");
const KEY_SETTINGS = 31;
const KEY_TILE = 9;
const SENSOR = '/mockcpu/0';

// Wait for a sendToPropertyInspector message containing sourceProfiles
// Waits for the status that shows what the test just asked for. The plugin
// sends a status after every change, and one more when Stream Deck hands back
// settings the plugin stored, so a test names the state it waits for.
function waitForStatus(ws, shows = () => true, timeoutMs = 8000) {
  return waitForMessage(ws, msg => {
    if (msg.event !== 'sendToPropertyInspector') return undefined;
    const pl = msg.payload || {};
    if (Array.isArray(pl.sourceProfiles) && shows(pl)) return pl;
  }, timeoutMs);
}

async function run() {
  console.log('── source profiles tests ──');

  await mockReset();
  const { wsPort, piPort } = await waitForDeckBridge(20000);
  console.log(`DeckBridge: wsPort=${wsPort} piPort=${piPort}`);

  await deleteSlot(piPort, KEY_SETTINGS);
  await deleteSlot(piPort, KEY_TILE);
  await sleep(300);

  const settingsCtx = await createSlot(piPort, KEY_SETTINGS, SETTINGS_ACTION);
  await sleep(800);

  await prepareSource(wsPort, settingsCtx);
  await sleep(1500);

  const { ws, payload: initPayload } = await connectPI(wsPort, settingsCtx, SETTINGS_ACTION);
  // A run that stopped halfway leaves its profile behind in the emulator's
  // settings; remove those first, so they do not pile up.
  let initialProfiles = initPayload.sourceProfiles || [];
  for (const stale of initialProfiles.filter(p => p.name === 'Test Profile' || p.name === 'New Source')) {
    const goneP = waitForStatus(ws, pl => !pl.sourceProfiles.some(p => p.id === stale.id));
    sendToPlugin(ws, settingsCtx, SETTINGS_ACTION, { deleteSourceProfile: stale.id });
    initialProfiles = (await goneP).sourceProfiles;
  }
  const initialDefault  = initPayload.defaultSourceProfileId || '';

  console.log(`initial profiles: ${initialProfiles.length}, default: ${initialDefault}`);

  // ── TEST 1: Add source profile ───────────────────────────────────────────────
  console.log('\n[test 1] add source profile');

  const addResultP = waitForStatus(ws, pl => pl.sourceProfiles.length === initialProfiles.length + 1);
  sendToPlugin(ws, settingsCtx, SETTINGS_ACTION, { addSourceProfile: true });
  const addResult = await addResultP;

  if (addResult.sourceProfiles.length === initialProfiles.length + 1) {
    pass('test 1a — profile count increased by 1');
  } else {
    fail(`test 1a — expected ${initialProfiles.length + 1}, got ${addResult.sourceProfiles.length}`);
  }

  const newProfile = addResult.sourceProfiles.find(p => !initialProfiles.find(e => e.id === p.id));
  if (!newProfile) { ws.close(); throw new Error('new profile not found in response'); }

  if (addResult.selectedSourceProfileId === newProfile.id) {
    pass('test 1c — the settings tile shows the profile it added');
  } else {
    fail(`test 1c — the settings tile shows ${addResult.selectedSourceProfileId}, expected the added profile ${newProfile.id}`);
  }

  if (newProfile.name === 'New Source') {
    pass(`test 1b — new profile default name: ${newProfile.name}`);
  } else {
    fail(`test 1b — expected 'New Source', got: ${newProfile.name}`);
  }

  // ── TEST 2: Update profile host/port ─────────────────────────────────────────
  console.log('\n[test 2] update profile host/port');

  const updateResultP = waitForStatus(ws, pl => pl.sourceProfiles.some(p => p.id === newProfile.id && p.name === 'Test Profile'));
  sendToPlugin(ws, settingsCtx, SETTINGS_ACTION, {
    setSourceProfile: { id: newProfile.id, name: 'Test Profile', host: '192.168.1.99', port: 8090 }
  });
  const updateResult = await updateResultP;

  const updated = updateResult.sourceProfiles.find(p => p.id === newProfile.id);
  if (updated && updated.name === 'Test Profile' && updated.host === '192.168.1.99' && updated.port === 8090) {
    pass('test 2 — name, host, port updated correctly');
  } else {
    fail(`test 2 — expected {name:Test Profile, host:192.168.1.99, port:8090}, got: ${JSON.stringify(updated)}`);
  }

  // ── TEST 3: Set profile as default ───────────────────────────────────────────
  console.log('\n[test 3] set profile as default');

  const setDefaultP = waitForStatus(ws, pl => pl.defaultSourceProfileId === newProfile.id);
  sendToPlugin(ws, settingsCtx, SETTINGS_ACTION, { setDefaultSourceProfile: newProfile.id });
  const setDefaultResult = await setDefaultP;

  if (setDefaultResult.defaultSourceProfileId === newProfile.id) {
    pass('test 3a — defaultSourceProfileId updated');
  } else {
    fail(`test 3a — expected ${newProfile.id}, got: ${setDefaultResult.defaultSourceProfileId}`);
  }

  // Verify persisted in global settings file
  await sleep(300);
  const gs = readGlobalSettings();
  if (gs.defaultSourceProfileId === newProfile.id) {
    pass('test 3b — default persisted to global settings file');
  } else {
    fail(`test 3b — global settings defaultSourceProfileId: ${gs.defaultSourceProfileId}`);
  }

  // Restore original default
  const restoreP = waitForStatus(ws, pl => pl.defaultSourceProfileId === initialDefault);
  sendToPlugin(ws, settingsCtx, SETTINGS_ACTION, { setDefaultSourceProfile: initialDefault });
  await restoreP;
  await sleep(300);

  // ── TEST 5-7: a tile and the sources ────────────────────────────────────────
  // Two profiles exist here: the default one (the mock) and "Test Profile".
  const tileCtx = await createSlot(piPort, KEY_TILE, READING_ACTION);
  await sleep(800);
  {
    const { ws: tws } = await connectPI(wsPort, tileCtx, READING_ACTION);
    const nextCatalog = () => waitForMessage(tws, msg => {
      if (msg.event !== 'sendToPropertyInspector') return undefined;
      const pl = msg.payload || {};
      if (pl.catalog) return pl.catalog;
    });
    // The tile's stored settings are read from the emulator's profile, not
    // through a second inspector connection: the emulator sends the plugin's
    // answers to the newest connection of a tile only.
    const sourcesOfReadings = catalog => [...new Set((catalog.readings || []).map(r => {
      const i = String(r.sensorUid).indexOf('::');
      return i >= 0 ? r.sensorUid.slice(0, i) : '';
    }))];

    // The plugin answers the inspector as soon as it is connected: that
    // catalog is in the buffer of the connection before anyone waits for it.
    let catalogP;
    const opened = tws.piPayloads.find(pl => pl.catalog);
    const first = opened ? opened.catalog : await nextCatalog();
    // The inspector of a Reading tile gets the readings of its sensor when
    // the sensor is chosen, as the list it shows.
    const readingsP = waitForMessage(tws, msg => {
      const pl = (msg.event === 'sendToPropertyInspector' && msg.payload) || {};
      if (Array.isArray(pl.readings) && pl.readings.length > 0) return pl.readings;
    });
    sdpi(tws, tileCtx, READING_ACTION, 'sensorSelect', SENSOR);
    const reading = (await readingsP)[0];
    if (!reading) { tws.close(); throw new Error(`no reading of ${SENSOR} for the inspector`); }
    await sleep(500);
    sdpi(tws, tileCtx, READING_ACTION, 'readingSelect', String(reading.id));
    await sleep(800);

    console.log('\n[test 5] the source list and the catalog per source');
    const ids = (first.sources || []).map(src => src.id);
    const names = (first.sources || []).map(src => src.name);
    if (ids[0] === '' && names[0] === 'Default' && ids.includes(newProfile.id) && !ids.includes(initialDefault)) {
      pass('test 5a — the default profile is listed once, as "Default", next to the other profile');
    } else {
      fail(`test 5a — sources ${JSON.stringify(first.sources)}, default profile ${initialDefault}`);
    }
    // A Reading inspector reads the sensors, the sources and the favorites of
    // the catalog. The readings of a whole source are for the dial inspector,
    // which lists them for its pages: a Reading inspector that waits for them
    // opens later for nothing.
    const sensorUids = (first.sensors || []).map(x => x.uid);
    if (first.source === '' && sensorUids.includes(SENSOR) && (first.readings || []).length === 0) {
      pass('test 5b — the catalog of a Reading tile on Default lists the sensors and carries no readings');
    } else {
      fail(`test 5b — catalog source ${JSON.stringify(first.source)}, ${sensorUids.length} sensors, ${(first.readings || []).length} readings`);
    }
    const dial = ((await (await fetch(`http://127.0.0.1:${piPort}/api/state`)).json()).slots || []).find(x => x && x.actionId === DIAL_ACTION);
    if (!dial) throw new Error('no dial in the emulator');
    const { ws: dws } = await connectPI(wsPort, dial.context, DIAL_ACTION);
    const nextDialCatalog = () => waitForMessage(dws, msg => {
      const pl = (msg.event === 'sendToPropertyInspector' && msg.payload) || {};
      if (pl.catalog) return pl.catalog;
    });
    // "Test Profile" has no source behind it: its catalog names it and has
    // no reading of another profile.
    for (const [source, name, want] of [['', 'the default profile', 1], [newProfile.id, 'the other profile', 0]]) {
      const dialCatalogP = nextDialCatalog();
      sendToPlugin(dws, dial.context, DIAL_ACTION, { requestCatalogSource: source });
      const dialCatalog = await dialCatalogP;
      const of = sourcesOfReadings(dialCatalog);
      if (dialCatalog.source === source && of.length === want && of.every(x => x === source)) {
        pass(`test 5c — the catalog of the dial inspector carries the readings of ${name} only`);
      } else {
        fail(`test 5c — dial catalog source ${JSON.stringify(dialCatalog.source)}, readings of ${JSON.stringify(of)}`);
      }
    }
    dws.close();

    console.log('\n[test 6] tile source');
    sendToPlugin(tws, tileCtx, READING_ACTION, { setTileSource: newProfile.id });
    await sleep(1000);
    let ts = getSlotSettings(tileCtx) || {};
    if (ts.sensorUid === `${newProfile.id}::${SENSOR}` && String(ts.readingId) === String(reading.id)) {
      pass('test 6a — the sensor moves to the other profile, the reading stays');
    } else {
      fail(`test 6a — sensorUid ${ts.sensorUid}, readingId ${ts.readingId}`);
    }
    catalogP = nextCatalog();
    sendToPlugin(tws, tileCtx, READING_ACTION, { requestCatalogSource: '' });
    const local = await catalogP;
    if (local.source === '' && (local.sensors || []).some(x => x.uid === SENSOR)) {
      pass('test 6b — requestCatalogSource answers the Reading inspector with the catalog of the default profile');
    } else {
      fail(`test 6b — catalog source ${JSON.stringify(local.source)}, ${(local.sensors || []).length} sensors`);
    }
    sendToPlugin(tws, tileCtx, READING_ACTION, { setTileSource: '' });
    await sleep(1000);
    ts = getSlotSettings(tileCtx) || {};
    if (ts.sensorUid === SENSOR) pass('test 6c — the sensor moves back to Default');
    else fail(`test 6c — sensorUid ${ts.sensorUid}`);

    console.log('\n[test 7] a tile on a profile that becomes the default');
    sendToPlugin(tws, tileCtx, READING_ACTION, { setTileSource: newProfile.id });
    await sleep(1000);
    const becomeDefaultP = waitForStatus(ws, pl => pl.defaultSourceProfileId === newProfile.id);
    sendToPlugin(ws, settingsCtx, SETTINGS_ACTION, { setDefaultSourceProfile: newProfile.id });
    await becomeDefaultP;
    await sleep(1000);
    ts = getSlotSettings(tileCtx) || {};
    if (ts.sensorUid === SENSOR) pass('test 7 — the tile is stored on Default once its profile is the default');
    else fail(`test 7 — sensorUid ${ts.sensorUid}, expected ${SENSOR}`);
    const backP = waitForStatus(ws, pl => pl.defaultSourceProfileId === initialDefault);
    sendToPlugin(ws, settingsCtx, SETTINGS_ACTION, { setDefaultSourceProfile: initialDefault });
    await backP;
    await sleep(300);
    tws.close();
  }
  await deleteSlot(piPort, KEY_TILE);

  // ── TEST 4: Delete profile ────────────────────────────────────────────────────
  console.log('\n[test 4] delete profile');

  const deleteResultP = waitForStatus(ws, pl => !pl.sourceProfiles.some(p => p.id === newProfile.id));
  sendToPlugin(ws, settingsCtx, SETTINGS_ACTION, { deleteSourceProfile: newProfile.id });
  const deleteResult = await deleteResultP;

  const stillThere = deleteResult.sourceProfiles.find(p => p.id === newProfile.id);
  if (!stillThere) {
    pass('test 4a — profile removed from list');
  } else {
    fail(`test 4a — profile still present after delete`);
  }

  if (deleteResult.selectedSourceProfileId === deleteResult.defaultSourceProfileId) {
    pass('test 4c — the settings tile is back on the default profile');
  } else {
    fail(`test 4c — the settings tile shows ${deleteResult.selectedSourceProfileId}, expected the default ${deleteResult.defaultSourceProfileId}`);
  }

  if (deleteResult.sourceProfiles.length === initialProfiles.length) {
    pass('test 4b — profile count back to initial');
  } else {
    fail(`test 4b — expected ${initialProfiles.length}, got ${deleteResult.sourceProfiles.length}`);
  }

  ws.close();

  // ── Cleanup ─────────────────────────────────────────────────────────────────
  await mockReset();
  await deleteSlot(piPort, KEY_SETTINGS);

  summary();
}

run().catch(e => { console.error(e); process.exit(1); });
