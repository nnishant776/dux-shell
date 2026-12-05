package audio

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const dump = `[
  {"id": 50, "type": "PipeWire:Interface:Client", "info": {"props": {"application.process.binary": "pipewire", "pipewire.sec.pid": 4242}}},
  {"id": 51, "type": "PipeWire:Interface:Client", "info": {"props": {"application.process.binary": ".pipewire-wrapped", "pipewire.sec.pid": 4343}}},
  {"id": 60, "type": "PipeWire:Interface:Client", "info": {"props": {"application.process.binary": "firefox", "pipewire.sec.pid": 5000}}},
  {"id": 70, "type": "PipeWire:Interface:Client", "info": {"props": {"application.process.binary": "pipewire", "pipewire.sec.pid": 6000}}},
  {"id": 80, "type": "PipeWire:Interface:Metadata", "props": {"metadata.name": "default"}, "metadata": []},
  {"id": 100, "type": "PipeWire:Interface:Node", "info": {"props": {"node.name": "dms_combined_output", "client.id": 50}}},
  {"id": 101, "type": "PipeWire:Interface:Node", "info": {"props": {"node.name": "output.dms_combined_output_alsa_output.x", "client.id": 50}}},
  {"id": 102, "type": "PipeWire:Interface:Node", "info": {"props": {"node.name": "dms_combined_output", "client.id": 51}}},
  {"id": 103, "type": "PipeWire:Interface:Node", "info": {"props": {"node.name": "dms_combined_output", "client.id": 60}}},
  {"id": 104, "type": "PipeWire:Interface:Node", "info": {"props": {"node.name": "other_combine", "client.id": 70}}},
  {"id": 105, "type": "PipeWire:Interface:Node", "info": null}
]`

func TestLeftoverCombinedSinksArePipeWireClientsOwningOurSink(t *testing.T) {
	assert.Equal(t, []int{4242, 4343}, leftoverPIDs([]byte(dump)))
	assert.Empty(t, leftoverPIDs([]byte(`not json`)))
}
