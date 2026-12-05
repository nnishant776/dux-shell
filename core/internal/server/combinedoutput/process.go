package combinedoutput

import (
	"bytes"
	"errors"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
)

type process interface {
	// Wait returns once the process has exited, with the last line it logged.
	Wait() error
	Stop()
}

type pipewireProcess struct {
	cmd    *exec.Cmd
	stderr *tailBuffer
	done   chan struct{}
	err    error
}

func startPipeWire(bin, confPath string) (process, error) {
	cmd := exec.Command(bin, "-c", confPath)
	cmd.SysProcAttr = sysProcAttr()
	stderr := &tailBuffer{}
	cmd.Stderr = stderr
	p := &pipewireProcess{cmd: cmd, stderr: stderr, done: make(chan struct{})}
	started := make(chan error, 1)
	go func() {
		// Pdeathsig fires when the starting thread exits, not the process, and
		// the runtime retires idle threads: keep this one until the child is gone.
		runtime.LockOSThread()
		if err := cmd.Start(); err != nil {
			started <- err
			return
		}
		started <- nil
		err := cmd.Wait()
		if line := stderr.lastLine(); line != "" {
			err = errors.New(line)
		}
		p.err = err
		close(p.done)
	}()
	if err := <-started; err != nil {
		return nil, err
	}
	return p, nil
}

func (p *pipewireProcess) Wait() error {
	<-p.done
	return p.err
}

// Stop waits for the exit so a new combined sink never appears next to the old one.
func (p *pipewireProcess) Stop() {
	_ = p.cmd.Process.Signal(syscall.SIGTERM)
	select {
	case <-p.done:
	case <-time.After(2 * time.Second):
		_ = p.cmd.Process.Kill()
		<-p.done
	}
}

const tailSize = 4096

type tailBuffer struct {
	mu  sync.Mutex
	buf []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, p...)
	if len(t.buf) > tailSize {
		t.buf = t.buf[len(t.buf)-tailSize:]
	}
	return len(p), nil
}

func (t *tailBuffer) lastLine() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	lines := bytes.Split(bytes.TrimSpace(t.buf), []byte("\n"))
	return strings.TrimSpace(string(lines[len(lines)-1]))
}
