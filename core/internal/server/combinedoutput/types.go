package combinedoutput

// NodeName is the combined sink's node.name. The module names each of its
// playback streams "output.<NodeName>_<device node.name>".
const NodeName = "dms_combined_output"

type Member struct {
	Name  string `json:"name"`
	Label string `json:"label,omitempty"`
}

type State struct {
	Enabled  bool     `json:"enabled"`
	Members  []Member `json:"members"`
	Running  bool     `json:"running"`
	NodeName string   `json:"nodeName"`
	Error    string   `json:"error,omitempty"`
}

type storedConfig struct {
	Enabled bool     `json:"enabled"`
	Members []Member `json:"members"`
}
