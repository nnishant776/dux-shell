package audio

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"sync"
	"time"

	"github.com/duxlabs-dev/dux-shell/core/internal/log"
	"github.com/duxlabs-dev/dux-shell/core/internal/server/pubsub"
)

const (
	maxRestarts = 5
	// a process that ran this long before exiting starts a fresh run of restarts
	stableAfter = 30 * time.Second
)

type Manager struct {
	mu       sync.Mutex
	cfg      storedConfig
	cfgPath  string
	confPath string

	start        func(confPath string) (process, error)
	listStreams  func() []int
	moveStreams  func([]int)
	restartDelay func(failures int) time.Duration
	now          func() time.Time

	proc      process
	startedAt time.Time
	failures  int
	lastErr   string
	restart   *time.Timer
	closed    bool

	subscribers pubsub.Broker[State]
}

func NewManager() (*Manager, error) {
	bin, err := exec.LookPath("pipewire")
	if err != nil {
		return nil, errors.New("pipewire not found in PATH")
	}
	m := newManager(ConfigPath(), combinedConfPath(), func(conf string) (process, error) {
		return startPipeWire(bin, conf)
	})
	m.listStreams = streamsOnCombined
	m.moveStreams = moveToCombined
	m.apply()
	return m, nil
}

func newManager(cfgPath, confPath string, start func(string) (process, error)) *Manager {
	return &Manager{
		cfg:          loadConfig(cfgPath),
		cfgPath:      cfgPath,
		confPath:     confPath,
		start:        start,
		listStreams:  func() []int { return nil },
		moveStreams:  func([]int) {},
		restartDelay: func(failures int) time.Duration { return time.Duration(failures) * time.Second },
		now:          time.Now,
	}
}

func (m *Manager) Close() {
	m.mu.Lock()
	m.closed = true
	m.stopLocked()
	m.mu.Unlock()
	m.subscribers.Close()
}

func (m *Manager) Subscribe(id string) chan State {
	return m.subscribers.Subscribe(id)
}

func (m *Manager) Unsubscribe(id string, ch chan State) {
	m.subscribers.Unsubscribe(id, ch)
}

func (m *Manager) GetState() State {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.stateLocked()
}

func (m *Manager) SetCombinedOutputEnabled(enabled bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.cfg.CombinedOutput.Enabled == enabled {
		return nil
	}
	m.cfg.CombinedOutput.Enabled = enabled
	return m.saveAndApplyLocked()
}

// SetCombinedOutputMembers keeps the first entry for each device: Bluetooth outputs of one
// device share a match rule.
func (m *Manager) SetCombinedOutputMembers(members []Member) error {
	seen := map[string]bool{}
	unique := []Member{}
	for _, mem := range members {
		if !validName(mem.Name) {
			return fmt.Errorf("invalid output name %q", mem.Name)
		}
		key := matchPattern(mem.Name)
		if seen[key] {
			continue
		}
		seen[key] = true
		unique = append(unique, mem)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if slices.Equal(m.cfg.CombinedOutput.Members, unique) {
		return nil
	}
	m.cfg.CombinedOutput.Members = unique
	return m.saveAndApplyLocked()
}

func (m *Manager) apply() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.applyLocked()
}

func (m *Manager) saveAndApplyLocked() error {
	err := saveConfig(m.cfgPath, m.cfg)
	m.failures = 0
	m.applyLocked()
	return err
}

func (m *Manager) applyLocked() {
	defer m.publishLocked()
	if m.restart != nil {
		m.restart.Stop()
		m.restart = nil
	}
	if !m.cfg.CombinedOutput.Enabled || len(m.cfg.CombinedOutput.Members) == 0 {
		m.stopLocked()
		m.lastErr = ""
		os.Remove(m.confPath)
		return
	}
	conf, err := render(m.cfg.CombinedOutput.Members)
	if err != nil {
		m.stopLocked()
		m.lastErr = err.Error()
		return
	}
	if old, err := os.ReadFile(m.confPath); err == nil && string(old) == conf && m.proc != nil {
		return
	}
	if err := writeFileAtomic(m.confPath, []byte(conf)); err != nil {
		m.lastErr = err.Error()
		return
	}
	var streams []int
	if m.proc != nil {
		streams = m.listStreams()
	}
	m.stopLocked()
	m.startLocked()
	if m.proc != nil && len(streams) > 0 {
		go m.moveStreams(streams)
	}
}

func (m *Manager) startLocked() {
	p, err := m.start(m.confPath)
	if err != nil {
		m.lastErr = err.Error()
		return
	}
	m.proc = p
	m.startedAt = m.now()
	m.lastErr = ""
	go m.watch(p)
}

func (m *Manager) stopLocked() {
	p := m.proc
	m.proc = nil
	if p != nil {
		p.Stop()
	}
}

func (m *Manager) watch(p process) {
	err := p.Wait()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.proc != p || m.closed {
		return
	}
	m.proc = nil
	if m.now().Sub(m.startedAt) >= stableAfter {
		m.failures = 0
	}
	m.failures++
	msg := "the combined output stopped"
	if err != nil {
		msg = fmt.Sprintf("%s: %v", msg, err)
	}
	log.Warnf("combined output: %s", msg)
	m.lastErr = msg
	if m.failures <= maxRestarts {
		m.restart = time.AfterFunc(m.restartDelay(m.failures), m.restartAfterFailure)
	}
	m.publishLocked()
}

func (m *Manager) restartAfterFailure() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed || m.proc != nil || !m.cfg.CombinedOutput.Enabled || len(m.cfg.CombinedOutput.Members) == 0 {
		return
	}
	m.restart = nil
	m.startLocked()
	m.publishLocked()
}

func (m *Manager) stateLocked() State {
	return State{CombinedOutput: CombinedOutput{
		Enabled:  m.cfg.CombinedOutput.Enabled,
		Members:  append([]Member{}, m.cfg.CombinedOutput.Members...),
		Running:  m.proc != nil,
		NodeName: CombinedNodeName,
		Error:    m.lastErr,
	}}
}

func (m *Manager) publishLocked() {
	m.subscribers.PublishLatest(m.stateLocked())
}
