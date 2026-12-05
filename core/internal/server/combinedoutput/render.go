package combinedoutput

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// Only characters PipeWire puts in node names, which keeps quotes and
	// newlines out of the generated SPA-JSON.
	nodeNameRe = regexp.MustCompile(`^[A-Za-z0-9_.:@+\-]{1,200}$`)
	btMACRe    = regexp.MustCompile(`^[0-9A-F]{2}(_[0-9A-F]{2}){5}$`)
)

func validName(name string) bool {
	return nodeNameRe.MatchString(name)
}

// A Bluetooth node name ends in a profile index that changes between
// connections, so its rule matches any output of the device ("~": regex).
func matchPattern(name string) string {
	rest, ok := strings.CutPrefix(name, "bluez_output.")
	if !ok {
		return name
	}
	mac, _, ok := strings.Cut(rest, ".")
	if !ok || !btMACRe.MatchString(mac) {
		return name
	}
	return "~^bluez_output[.]" + mac + "[.]"
}

// Run with `pipewire -c`; the module links each matching output again when it reappears.
func render(members []Member) (string, error) {
	var b strings.Builder
	b.WriteString(`context.spa-libs = {
    audio.convert.* = audioconvert/libspa-audioconvert
    support.*       = support/libspa-support
}

context.modules = [
    { name = libpipewire-module-rt
        args = { }
        flags = [ ifexists nofail ]
    }
    { name = libpipewire-module-protocol-native }
    { name = libpipewire-module-client-node }
    { name = libpipewire-module-adapter }
    { name = libpipewire-module-combine-stream
        args = {
            combine.mode = sink
            node.name = "` + NodeName + `"
            node.description = "Combined output"
            combine.latency-compensate = true
            combine.props = {
                audio.position = [ FL FR ]
            }
            stream.props = {
                stream.dont-remix = true
            }
            stream.rules = [
`)
	for _, m := range members {
		if !validName(m.Name) {
			return "", fmt.Errorf("invalid output name %q", m.Name)
		}
		fmt.Fprintf(&b, `                {   matches = [ { media.class = "Audio/Sink" node.name = "%s" } ]
                    actions = { create-stream = { } }
                }
`, matchPattern(m.Name))
	}
	b.WriteString(`            ]
        }
    }
]
`)
	return b.String(), nil
}
