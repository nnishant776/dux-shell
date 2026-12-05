package audio

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"os/exec"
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
		last := lastLine(stderr)
		// Wait closes the pipe, so it must come after reading to EOF.
		err := cmd.Wait()
		if last != "" {
			err = errors.New(last)
		}
		p.err = err
		close(p.done)
	}()
	return p, nil
}

const maxLineSize = 1 << 20

// lastLine reads r to EOF and returns its last non-blank line, cut to
// maxLineSize: ReadLine hands a long line over in parts, so no more than
// that is ever held.
func lastLine(r io.Reader) string {
	var last, line []byte
	lines := bufio.NewReader(r)
	for {
		part, isPrefix, err := lines.ReadLine()
		line = append(line, part[:min(len(part), maxLineSize-len(line))]...)
		if isPrefix {
			continue
		}
		if trimmed := bytes.TrimSpace(line); len(trimmed) > 0 {
			last = append(last[:0], trimmed...)
		}
		line = line[:0]
		if err != nil {
			return string(last)
		}
	}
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
