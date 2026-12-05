package audio

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeProcess struct {
	exit    chan error
	once    sync.Once
	conf    string
	stopped bool
}

func (p *fakeProcess) Wait() error { return <-p.exit }

func (p *fakeProcess) Stop() {
	p.stopped = true
	p.once.Do(func() { p.exit <- nil })
}

// starter records every start with the config the process was started on.
type starter struct {
	mu     sync.Mutex
	procs  []*fakeProcess
	starts chan *fakeProcess
	crash  error
}

func (s *starter) start(confPath string) (process, error) {
	data, err := os.ReadFile(confPath)
	if err != nil {
		return nil, err
	}
	p := &fakeProcess{exit: make(chan error, 1), conf: string(data)}
	if s.crash != nil {
		p.once.Do(func() { p.exit <- s.crash })
	}
	s.mu.Lock()
	s.procs = append(s.procs, p)
	s.mu.Unlock()
	s.starts <- p
	return p, nil
}

func (s *starter) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.procs)
}

func newTestManager(t *testing.T, dir string, s *starter) *Manager {
	t.Helper()
	m := newManager(filepath.Join(dir, "audio.json"), filepath.Join(dir, "combined-output.conf"), s.start)
	m.restartDelay = func(int) time.Duration { return 0 }
	t.Cleanup(m.Close)
	return m
}

func nextStart(t *testing.T, s *starter) *fakeProcess {
	t.Helper()
	select {
	case p := <-s.starts:
		return p
	case <-time.After(5 * time.Second):
		t.Fatal("the combine process was not started")
		return nil
	}
}

var (
	speakers   = Member{Name: "alsa_output.pci-0000_00_1f.3.analog-stereo", Label: "Speakers"}
	headphones = Member{Name: "bluez_output.AA_BB_CC_DD_EE_FF.1", Label: "Headphones"}
)

func TestSelectionChangesRestartOnlyWhenTheRulesChange(t *testing.T) {
	s := &starter{starts: make(chan *fakeProcess, 16)}
	m := newTestManager(t, t.TempDir(), s)

	require.NoError(t, m.SetCombinedOutputMembers([]Member{speakers}))
	first := nextStart(t, s)
	assert.Contains(t, first.conf, `node.name = "`+speakers.Name+`"`)

	speakersRenamed := speakers
	speakersRenamed.Label = "Desk speakers"
	require.NoError(t, m.SetCombinedOutputMembers([]Member{speakersRenamed}))
	assert.Equal(t, 1, s.count(), "a label change keeps the same rules")
	assert.False(t, first.stopped)

	require.NoError(t, m.SetCombinedOutputMembers([]Member{speakersRenamed, headphones}))
	second := nextStart(t, s)
	assert.True(t, first.stopped)
	assert.Contains(t, second.conf, `node.name = "~^bluez_output[.]AA_BB_CC_DD_EE_FF[.]"`)
	assert.True(t, m.GetState().CombinedOutput.Running)
}

func TestTurningOffStopsTheProcessAndKeepsTheSelectionAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	s := &starter{starts: make(chan *fakeProcess, 16)}
	m := newTestManager(t, dir, s)
	require.NoError(t, m.SetCombinedOutputMembers([]Member{speakers, headphones}))
	p := nextStart(t, s)

	require.NoError(t, m.SetCombinedOutputEnabled(false))
	assert.True(t, p.stopped)
	assert.NoFileExists(t, filepath.Join(dir, "combined-output.conf"))
	state := m.GetState().CombinedOutput
	assert.False(t, state.Running)
	assert.Equal(t, []Member{speakers, headphones}, state.Members)

	restarted := newTestManager(t, dir, s)
	restarted.apply()
	assert.Equal(t, 1, s.count(), "off survives a restart")

	require.NoError(t, restarted.SetCombinedOutputEnabled(true))
	assert.Contains(t, nextStart(t, s).conf, "AA_BB_CC_DD_EE_FF")
}

func TestOneBluetoothDeviceIsOneMember(t *testing.T) {
	s := &starter{starts: make(chan *fakeProcess, 16)}
	m := newTestManager(t, t.TempDir(), s)
	otherProfile := Member{Name: "bluez_output.AA_BB_CC_DD_EE_FF.2"}
	require.NoError(t, m.SetCombinedOutputMembers([]Member{headphones, otherProfile}))
	assert.Equal(t, []Member{headphones}, m.GetState().CombinedOutput.Members)
}

func TestNamesThatWouldBreakTheConfigAreRejected(t *testing.T) {
	s := &starter{starts: make(chan *fakeProcess, 16)}
	m := newTestManager(t, t.TempDir(), s)
	for _, name := range []string{`speakers" } ] actions = { }`, "speakers\nnode.name = x", ""} {
		assert.Error(t, m.SetCombinedOutputMembers([]Member{{Name: name}}), name)
	}
	assert.Equal(t, 0, s.count())
}

func TestACrashingProcessIsRestartedThenReportedAsFailed(t *testing.T) {
	s := &starter{starts: make(chan *fakeProcess, 16), crash: errors.New("can't load module libpipewire-module-combine-stream")}
	m := newTestManager(t, t.TempDir(), s)
	updates := m.Subscribe("test")
	require.NoError(t, m.SetCombinedOutputMembers([]Member{speakers}))

	deadline := time.After(5 * time.Second)
	for {
		select {
		case update := <-updates:
			state := update.CombinedOutput
			if s.count() < maxRestarts+1 || state.Running {
				continue
			}
			assert.Contains(t, state.Error, "can't load module")
			m.mu.Lock()
			assert.Nil(t, m.restart, "no restart after the last attempt")
			m.mu.Unlock()
			assert.Equal(t, maxRestarts+1, s.count())
			return
		case <-deadline:
			t.Fatalf("expected %d starts, got %d", maxRestarts+1, s.count())
		}
	}
}

func TestMatchPattern(t *testing.T) {
	for name, want := range map[string]string{
		"bluez_output.AA_BB_CC_DD_EE_FF.1":          "~^bluez_output[.]AA_BB_CC_DD_EE_FF[.]",
		"bluez_output.AA_BB_CC_DD_EE_FF.a2dp-sink":  "~^bluez_output[.]AA_BB_CC_DD_EE_FF[.]",
		"bluez_output.not-a-mac.1":                  "bluez_output.not-a-mac.1",
		"alsa_output.usb-Focusrite_Scarlett-00.pro": "alsa_output.usb-Focusrite_Scarlett-00.pro",
	} {
		assert.Equal(t, want, matchPattern(name), name)
	}
	assert.False(t, strings.HasPrefix(matchPattern("xbluez_output.AA_BB_CC_DD_EE_FF.1"), "~"))
}
