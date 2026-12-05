package audio

import (
	"bufio"
	"errors"
	"io"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

type process interface {
	// Wait returns once the process has exited, with the last line it logged.
	Wait() error
	Stop()
}

type pipewireProcess struct {
	cmd  *exec.Cmd
	done chan struct{}
	err  error
}

func startPipeWire(bin, confPath string) (process, error) {
	cmd := exec.Command(bin, "-c", confPath)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &pipewireProcess{cmd: cmd, done: make(chan struct{})}
	go func() {
		last := ""
		lines := bufio.NewScanner(stderr)
		for lines.Scan() {
			if line := strings.TrimSpace(lines.Text()); line != "" {
				last = line
			}
		}
		// Wait closes the pipe, so it must come after reading. A line too long
		// for the scanner ends the loop early: drain the rest so the process
		// never blocks on a full pipe.
		_, _ = io.Copy(io.Discard, stderr)
		err := cmd.Wait()
		if last != "" {
			err = errors.New(last)
		}
		p.err = err
		close(p.done)
	}()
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
