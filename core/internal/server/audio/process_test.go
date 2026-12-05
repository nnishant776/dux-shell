package audio

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// startPipeWire runs `<bin> -c <arg>`, so sh stands in for pipewire.
func waitFor(t *testing.T, script string) error {
	t.Helper()
	p, err := startPipeWire("sh", script)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- p.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(5 * time.Second):
		p.Stop()
		t.Fatal("the process did not finish")
		return nil
	}
}

func TestTheErrorIsTheLastLineTheProcessLogged(t *testing.T) {
	for script, want := range map[string]string{
		`echo starting >&2; echo "can't load module libpipewire-module-combine-stream" >&2; echo >&2; exit 3`: "can't load module libpipewire-module-combine-stream",
		`echo starting >&2; printf 'no newline at the end' >&2; exit 3`:                                       "no newline at the end",
	} {
		assert.EqualError(t, waitFor(t, script), want)
	}
}

func TestAnOverlongLogLineDoesNotStallTheProcess(t *testing.T) {
	_ = waitFor(t, `head -c 300000 /dev/zero | tr '\0' x >&2; exit 0`)
}
