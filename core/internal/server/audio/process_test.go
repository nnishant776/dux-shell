package audio

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLastLine(t *testing.T) {
	long := strings.Repeat("x", 3*maxLineSize)
	for name, c := range map[string]struct{ in, want string }{
		"blank lines after it": {"starting\ncan't load module\n\n  \n", "can't load module"},
		"no final newline":     {"starting\nno newline at the end", "no newline at the end"},
		"CRLF":                 {"line\r\n", "line"},
		"cut to the cap":       {long + "\n", long[:maxLineSize]},
		"read past a long one": {long + "\nafter\n", "after"},
		"nothing logged":       {"", ""},
	} {
		assert.Equal(t, c.want, lastLine(strings.NewReader(c.in)), name)
	}
}

// startPipeWire runs `<bin> -c <arg>`, so sh stands in for pipewire.
func TestTheProcessErrorIsItsLastLine(t *testing.T) {
	p, err := startPipeWire("sh", `echo starting >&2; echo "can't load module" >&2; exit 3`)
	require.NoError(t, err)
	done := make(chan error, 1)
	go func() { done <- p.Wait() }()
	select {
	case err := <-done:
		assert.EqualError(t, err, "can't load module")
	case <-time.After(5 * time.Second):
		p.Stop()
		t.Fatal("the process did not finish")
	}
}
