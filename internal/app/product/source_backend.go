package product

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/hashicorp/go-plugin"
	core "github.com/moeilijk/streamdeck-core/plugin"
	hwsensorsservice "github.com/moeilijk/streamdeck-core/service"
)

// The product-specific side of the sensor sources (see source_backend.go).
//
// Every source profile in the global settings is a source, with the profile
// id as source id and a bridge of its own: lhm-bridge on Windows, an HTTP
// client to lhm-companion on Linux. The primary source "" is the default
// profile, so a plain sensor UID follows the default when it changes. The
// default profile is listed as the primary source only, not under its own
// id as well: with one profile there is one source and nothing to choose.
// A UID that names the default profile by id is stored plain
// (default_profile.go).
//
// A tile can still name a profile that was removed. Such a source reads the
// LHM default endpoint 127.0.0.1:8085, as tiles on a removed profile did
// before sources moved into the sensor UID.

// primarySourceName is the name of the primary source in the source filter,
// as the Dial inspector named the "follow the default" choice.
const primarySourceName = "Default"

// removedProfileName names a source whose profile no longer exists.
const removedProfileName = "Removed profile"

// sourceRuntime holds the bridge process and gRPC client of one source
// profile. c, hw and peg are protected by mu.
type sourceRuntime struct {
	profile lhmSourceProfile
	mu      sync.RWMutex
	c       *plugin.Client
	hw      hwsensorsservice.HardwareService
	peg     core.ProcessExitGroup

	// The last poll time asked of the bridge, refreshed in the background so
	// a source that does not answer never holds up the others. Asking LHM
	// for its poll time fetches a new snapshot. Protected by pollMu.
	pollMu   sync.Mutex
	pollTime uint64
	pollOK   bool
	polled   bool          // a first answer (or timeout) is in
	pollDone chan struct{} // closed when the running poll is done; nil when none runs
}

// refreshPoll starts a poll of rt's bridge unless one is running, and returns
// the last result. The caller waits at most wait, so a source that does not
// answer keeps its last result and does not hold up the others; with
// waitFirst the first poll of a runtime is waited for up to timeout. A
// runtime without a bridge yet has no poll at all.
func (rt *sourceRuntime) refreshPoll(timeout, wait time.Duration, waitFirst bool) (uint64, bool) {
	rt.pollMu.Lock()
	if rt.pollDone == nil {
		done := make(chan struct{})
		rt.pollDone = done
		go func() {
			hw, err := rt.service()
			var pt uint64
			if err == nil {
				pt, err = core.WithTimeout(timeout, "poll time", hw.PollTime)
			}
			rt.pollMu.Lock()
			rt.pollTime, rt.pollOK = pt, err == nil
			if hw != nil {
				rt.polled = true
			}
			rt.pollDone = nil
			rt.pollMu.Unlock()
			close(done)
		}()
	}
	if waitFirst && !rt.polled {
		wait = timeout
	}
	done := rt.pollDone
	rt.pollMu.Unlock()

	if wait > 0 && done != nil {
		timer := time.NewTimer(wait)
		select {
		case <-done:
		case <-timer.C:
		}
		timer.Stop()
	}
	return rt.lastPoll()
}

// everPolled reports whether the bridge answered or failed a poll before.
func (rt *sourceRuntime) everPolled() bool {
	rt.pollMu.Lock()
	defer rt.pollMu.Unlock()
	return rt.polled
}

// lastPoll returns the last poll result without asking the bridge.
func (rt *sourceRuntime) lastPoll() (uint64, bool) {
	rt.pollMu.Lock()
	defer rt.pollMu.Unlock()
	return rt.pollTime, rt.pollOK
}

// resetPoll forgets the last poll result, after the endpoint changed.
func (rt *sourceRuntime) resetPoll() {
	rt.pollMu.Lock()
	rt.pollTime, rt.pollOK, rt.polled = 0, false, false
	rt.pollMu.Unlock()
}

// profileBackend serves the source profiles.
type profileBackend struct {
	p *core.Plugin

	mu       sync.RWMutex
	runtimes map[string]*sourceRuntime // by profile id, never ""

	startOnce sync.Once
	stopOnce  sync.Once
	stop      chan struct{}
}

func newProfileBackend(p *core.Plugin) *profileBackend {
	return &profileBackend{p: p, runtimes: map[string]*sourceRuntime{}, stop: make(chan struct{})}
}

// profileEndpoint builds the LHM endpoint URL for a source profile.
func profileEndpoint(prof lhmSourceProfile) string {
	host := prof.Host
	port := prof.Port
	if host == "" {
		host = "127.0.0.1"
	}
	if port <= 0 || port > 65535 {
		port = 8085
	}
	return fmt.Sprintf("http://%s:%d/data.json", host, port)
}

// catalogRetryWait is how long the catalog waits for a source that was
// never polled.
const catalogRetryWait = 500 * time.Millisecond

// sourcePollWait is how long Sources waits for the fresh poll of a source in
// use. A live source answers well within it, so tiles show this poll's data;
// a source that does not answer keeps its last result and holds up the
// others no longer than this.
const sourcePollWait = 500 * time.Millisecond

// Start creates a runtime for every source, brings each one in line with
// its profile and starts the bridges that are not running yet; the watchdog
// keeps them running.
func (b *profileBackend) Start() error {
	b.startOnce.Do(func() {
		go b.watch()
	})
	for _, id := range b.sourceIDs() {
		rt := b.runtime(id)
		go func() {
			if err := b.startClient(rt); err != nil {
				log.Printf("startSourceClient %s failed: %v\n", rt.profile.ID, err)
			}
		}()
	}
	return nil
}

// Stop ends the watchdog and every bridge.
func (b *profileBackend) Stop() {
	b.stopOnce.Do(func() {
		close(b.stop)
	})
	for _, rt := range b.allRuntimes() {
		rt.mu.Lock()
		if rt.c != nil {
			rt.c.Kill()
		}
		if rt.peg != nil {
			_ = rt.peg.Dispose()
		}
		rt.mu.Unlock()
	}
}

func (b *profileBackend) watch() {
	for {
		for _, rt := range b.allRuntimes() {
			rt.mu.RLock()
			needsStart := rt.hw == nil
			needsRestart := !needsStart && rt.c != nil && rt.c.Exited()
			rt.mu.RUnlock()

			if needsStart || needsRestart {
				if err := b.startClient(rt); err != nil {
					log.Printf("startSourceClient %s failed: %v\n", rt.profile.ID, err)
				}
			}
		}
		select {
		case <-b.stop:
			return
		case <-time.After(time.Second):
		}
	}
}

func (b *profileBackend) allRuntimes() []*sourceRuntime {
	b.mu.RLock()
	defer b.mu.RUnlock()
	out := make([]*sourceRuntime, 0, len(b.runtimes))
	for _, rt := range b.runtimes {
		out = append(out, rt)
	}
	return out
}

// primaryID is the profile behind the primary source.
func (b *profileBackend) primaryID() string {
	return defaultProfileID(b.p)
}

// profileID maps a source id to the profile that serves it.
func (b *profileBackend) profileID(sourceID string) string {
	if sourceID == hwsensorsservice.LocalSourceID {
		return b.primaryID()
	}
	return sourceID
}

// sourceIDs lists the profiles, in their stored order, and then the sources
// that tiles still name but that no profile serves any more.
func (b *profileBackend) sourceIDs() []string {
	profiles, _ := sourceProfiles(b.p)
	ids := make([]string, 0, len(profiles))
	known := map[string]bool{}
	for _, sp := range profiles {
		ids = append(ids, sp.ID)
		known[sp.ID] = true
	}

	var removed []string
	for id := range referencedSourceIDs(b.p) {
		if id != hwsensorsservice.LocalSourceID && !known[id] {
			removed = append(removed, id)
		}
	}
	sort.Strings(removed)
	return append(ids, removed...)
}

func (b *profileBackend) profileByID(id string) (lhmSourceProfile, bool) {
	profiles, _ := sourceProfiles(b.p)
	for _, sp := range profiles {
		if sp.ID == id {
			return sp, true
		}
	}
	return lhmSourceProfile{}, false
}

func sameSourceProfileEndpoint(a, b lhmSourceProfile) bool {
	return a.ID == b.ID && a.Host == b.Host && a.Port == b.Port
}

// runtime returns the runtime of a profile, creating it when absent, and
// restarts its bridge when the profile's endpoint changed. A profile that
// does not exist gets an empty profile, which reads 127.0.0.1:8085.
func (b *profileBackend) runtime(profileID string) *sourceRuntime {
	prof, known := b.profileByID(profileID)

	b.mu.Lock()
	rt := b.runtimes[profileID]
	if rt == nil {
		rt = &sourceRuntime{profile: prof}
		b.runtimes[profileID] = rt
	}
	b.mu.Unlock()

	if !known {
		return rt
	}
	rt.mu.Lock()
	if !sameSourceProfileEndpoint(rt.profile, prof) {
		if rt.c != nil {
			rt.c.Kill()
		}
		rt.profile = prof
		rt.c = nil
		rt.hw = nil
		rt.mu.Unlock()
		rt.resetPoll()
		return rt
	}
	rt.profile = prof // the name may have changed
	rt.mu.Unlock()
	return rt
}

func bridgeBinaryName() string {
	if runtime.GOOS == "windows" {
		return "./lhm-bridge.exe"
	}
	return "./lhm-bridge"
}

// startClient starts rt's bridge unless it is running.
func (b *profileBackend) startClient(rt *sourceRuntime) error {
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.hw != nil && (rt.c == nil || !rt.c.Exited()) {
		return nil
	}
	return startSourceClientLocked(rt)
}

// startSourceClientLocked starts the bridge for rt. Caller holds rt.mu.
func startSourceClientLocked(rt *sourceRuntime) error {
	if runtime.GOOS == "linux" {
		return startLinuxSource(rt)
	}
	cmd := exec.Command(bridgeBinaryName())
	cmd.Env = append(os.Environ(), "LHM_ENDPOINT="+profileEndpoint(rt.profile))

	client := plugin.NewClient(&plugin.ClientConfig{
		HandshakeConfig:  hwsensorsservice.Handshake,
		Plugins:          hwsensorsservice.PluginMap,
		Cmd:              cmd,
		AllowedProtocols: []plugin.Protocol{plugin.ProtocolGRPC},
		AutoMTLS:         true,
	})

	rpcClient, err := client.Client()
	if err != nil {
		return err
	}

	g, err := core.NewProcessExitGroup()
	if err == nil {
		if core.AttachProcessToJob(g, cmd.Process) == nil {
			rt.peg = g
		}
	}

	raw, err := rpcClient.Dispense(hwsensorsservice.PluginKey)
	if err != nil {
		return err
	}

	rt.c = client
	rt.hw = raw.(hwsensorsservice.HardwareService)
	return nil
}

// forget stops and drops the runtime of a deleted profile. A tile that still
// names the profile gets a new runtime with an empty profile.
func (b *profileBackend) forget(profileID string) {
	b.mu.Lock()
	rt := b.runtimes[profileID]
	delete(b.runtimes, profileID)
	b.mu.Unlock()
	if rt == nil {
		return
	}
	rt.mu.Lock()
	if rt.c != nil {
		rt.c.Kill()
	}
	rt.mu.Unlock()
}

// Restart kills and restarts the bridge of one source.
func (b *profileBackend) Restart(sourceID string) {
	rt := b.runtime(b.profileID(sourceID))
	rt.mu.Lock()
	defer rt.mu.Unlock()
	if rt.c != nil {
		rt.c.Kill()
	}
	_ = startSourceClientLocked(rt)
}

func (rt *sourceRuntime) service() (hwsensorsservice.HardwareService, error) {
	rt.mu.RLock()
	hw := rt.hw
	rt.mu.RUnlock()
	if hw == nil {
		return nil, fmt.Errorf("LHM bridge not ready")
	}
	return hw, nil
}

// profileSource is one source profile as a source.
type profileSource struct {
	id         string
	name       string
	pollTime   uint64
	available  bool
	pollPeriod time.Duration
}

func (s profileSource) ID() string                { return s.id }
func (s profileSource) Name() string              { return s.name }
func (s profileSource) PollTime() uint64          { return s.pollTime }
func (s profileSource) Available() bool           { return s.available }
func (s profileSource) PollPeriod() time.Duration { return s.pollPeriod }

// pollPeriod is how often a profile's poll time moves: the plugin fetches
// every source once per poll interval.
func (b *profileBackend) pollPeriod() time.Duration {
	return b.p.PollInterval()
}

// activeSourceIDs are the profiles whose poll time is kept fresh: the
// default profile, the sources the tiles on the deck read, and the profile a
// Settings tile shows. Other profiles are fetched only for the catalog.
func (b *profileBackend) activeSourceIDs() map[string]bool {
	active := map[string]bool{b.primaryID(): true}
	for id := range referencedSourceIDs(b.p) {
		active[b.profileID(id)] = true
	}
	for _, id := range selectedProfiles(b.p) {
		active[id] = true
	}
	return active
}

// Sources lists the primary source and then every other source by its own
// id, with the last poll time of each. The sources in use are polled in
// parallel, and Sources waits for them at most sourcePollWait (a source's
// first poll at most timeout); a source whose last poll failed is not waited
// for at all. A source that does not answer keeps its last result, is not
// available once that is stale, and does not hold up the others. Without any
// bridge up there is no source at all.
func (b *profileBackend) Sources(timeout time.Duration) ([]hwsensorsservice.Source, error) {
	ids := b.sourceIDs()
	primary := b.primaryID()
	period := b.pollPeriod()
	active := b.activeSourceIDs()

	type state struct {
		pollTime  uint64
		available bool
	}
	states := make([]state, len(ids))
	up := false
	var wg sync.WaitGroup
	for i, id := range ids {
		rt := b.runtime(id)
		if _, err := rt.service(); err == nil {
			up = true
		}
		if !active[id] {
			pt, ok := rt.lastPoll()
			states[i] = state{pollTime: pt, available: ok}
			continue
		}
		wg.Add(1)
		go func(i int, rt *sourceRuntime) {
			defer wg.Done()
			// Wait for the fresh poll of a source that answered last
			// time; one that did not is polled again in the background.
			wait := sourcePollWait
			if _, lastOK := rt.lastPoll(); rt.everPolled() && !lastOK {
				wait = 0
			}
			pt, ok := rt.refreshPoll(timeout, wait, true)
			states[i] = state{pollTime: pt, available: ok}
		}(i, rt)
	}
	wg.Wait()
	if !up {
		return nil, fmt.Errorf("LHM bridge not ready")
	}

	out := make([]hwsensorsservice.Source, 0, len(ids))
	primarySrc := profileSource{id: hwsensorsservice.LocalSourceID, name: primarySourceName, pollPeriod: period}
	for i, id := range ids {
		if id == primary {
			primarySrc.pollTime = states[i].pollTime
			primarySrc.available = states[i].available
		}
	}
	out = append(out, primarySrc)
	for i, id := range ids {
		if id == primary {
			continue
		}
		name := removedProfileName
		if prof, ok := b.profileByID(id); ok {
			name = prof.Name
			if name == "" {
				name = id
			}
		}
		out = append(out, profileSource{id: id, name: name, pollTime: states[i].pollTime, available: states[i].available, pollPeriod: period})
	}
	return out, nil
}

// qualifiedSensor is a bridge sensor with its source-qualified UID.
type qualifiedSensor struct {
	uid      string
	name     string
	sourceID string
	category string
}

func (s qualifiedSensor) ID() string       { return s.uid }
func (s qualifiedSensor) Name() string     { return s.name }
func (s qualifiedSensor) SourceID() string { return s.sourceID }
func (s qualifiedSensor) Category() string { return s.category }

// Sensors lists the sensors of the primary source with plain UIDs and those
// of every other profile with UIDs qualified by the profile id.
// All bridges are asked in parallel; one that does not answer within timeout
// is left out.
func (b *profileBackend) Sensors(timeout time.Duration) ([]hwsensorsservice.Sensor, error) {
	primary := b.primaryID()
	sourceIDs := []string{hwsensorsservice.LocalSourceID}
	for _, id := range b.sourceIDs() {
		if id != primary {
			sourceIDs = append(sourceIDs, id)
		}
	}
	lists := make([][]hwsensorsservice.Sensor, len(sourceIDs))
	errs := make([]error, len(sourceIDs))
	var wg sync.WaitGroup
	for i, sid := range sourceIDs {
		wg.Add(1)
		go func(i int, sid string) {
			defer wg.Done()
			rt := b.runtime(b.profileID(sid))
			// A source that was never polled gets a short chance. One whose
			// last poll failed is polled again in the background and left
			// out now, so the catalog never waits for a source that is gone;
			// it is listed once a later poll succeeds.
			if _, ok := rt.lastPoll(); !ok {
				wait := catalogRetryWait
				if rt.everPolled() {
					wait = 0
				}
				if _, ok = rt.refreshPoll(timeout, wait, false); !ok {
					errs[i] = fmt.Errorf("source %q not answering", sid)
					return
				}
			}
			hw, err := rt.service()
			if err != nil {
				errs[i] = err
				return
			}
			sensors, err := core.WithTimeout(timeout, "sensors", hw.Sensors)
			if err != nil {
				errs[i] = err
				return
			}
			for _, s := range sensors {
				lists[i] = append(lists[i], qualifiedSensor{
					uid:      hwsensorsservice.ComposeSensorUID(sid, s.ID()),
					name:     s.Name(),
					sourceID: sid,
					category: s.Category(),
				})
			}
		}(i, sid)
	}
	wg.Wait()

	var out []hwsensorsservice.Sensor
	answered := false
	for i := range sourceIDs {
		if errs[i] == nil {
			answered = true
			out = append(out, lists[i]...)
		}
	}
	if !answered {
		return nil, errs[0]
	}
	return out, nil
}

// Readings returns the readings of one sensor from the bridge of its source.
func (b *profileBackend) Readings(uid string, timeout time.Duration) ([]hwsensorsservice.Reading, error) {
	sourceID, sensorID := hwsensorsservice.SplitSensorUID(uid)
	hw, err := b.runtime(b.profileID(sourceID)).service()
	if err != nil {
		return nil, err
	}
	return core.WithTimeout(timeout, "readings", func() ([]hwsensorsservice.Reading, error) {
		return hw.ReadingsForSensorID(sensorID)
	})
}

// referencedSourceIDs collects the sources named in the sensor UIDs of the
// tiles that are on the deck now.
func referencedSourceIDs(p *core.Plugin) map[string]bool {
	ids := map[string]bool{}
	for _, uid := range p.SensorUIDsInUse() {
		sourceID, _ := hwsensorsservice.SplitSensorUID(uid)
		ids[sourceID] = true
	}
	return ids
}

// migrateSourceProfiles synthesises a Default profile from legacy LhmHost/LhmPort
// when SourceProfiles is empty.
// Returns true if migration happened and global settings should be persisted.
func migrateSourceProfiles(s *lhmGlobalSettings) bool {
	if len(s.SourceProfiles) > 0 {
		return false
	}
	host := s.LhmHost
	if host == "" {
		host = "127.0.0.1"
	}
	port := s.LhmPort
	if port <= 0 || port > 65535 {
		port = 8085
	}
	s.SourceProfiles = []lhmSourceProfile{
		{ID: "default", Name: "Default", Host: host, Port: port},
	}
	s.DefaultSourceProfileID = "default"
	// Drop legacy fields after migration
	s.LhmHost = ""
	s.LhmPort = 0
	// Favorites from before source profiles have plain sensor UIDs, which
	// read the primary source: the profile made here.
	return true
}

// setLhmEndpoint updates host/port on the default source profile; the
// backend restarts that profile's bridge.
func setLhmEndpoint(p *core.Plugin, host string, port int) {
	if host == "" {
		host = "127.0.0.1"
	}
	if port <= 0 || port > 65535 {
		port = 8085
	}

	defaultID := ""
	changed := false
	gs := changeSourceProfiles(p, func(s *lhmGlobalSettings) {
		defaultID = s.DefaultSourceProfileID
		for i := range s.SourceProfiles {
			sp := &s.SourceProfiles[i]
			if sp.ID == defaultID {
				if sp.Host != host || sp.Port != port {
					sp.Host = host
					sp.Port = port
					changed = true
				}
				break
			}
		}
	})

	if !changed {
		return
	}

	p.StoreGlobalSettings(gs, "setLhmEndpoint")
	p.SourcesChanged(true, "setLhmEndpoint")
	log.Printf("LHM endpoint changed to %s:%d for source %s, restarting bridge\n", host, port, defaultID)
}
