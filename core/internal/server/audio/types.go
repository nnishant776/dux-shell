package audio

// CombinedNodeName is the combined sink's node.name. The module names each
// of its playback streams "output.<CombinedNodeName>_<device node.name>".
const CombinedNodeName = "dms_combined_output"

type Member struct {
	Name  string `json:"name"`
	Label string `json:"label,omitempty"`
}

type CombinedOutput struct {
	Enabled  bool     `json:"enabled"`
	Members  []Member `json:"members"`
	Running  bool     `json:"running"`
	NodeName string   `json:"nodeName"`
	Error    string   `json:"error,omitempty"`
}

type State struct {
	CombinedOutput CombinedOutput `json:"combinedOutput"`
}

type combinedConfig struct {
	Enabled bool     `json:"enabled"`
	Members []Member `json:"members"`
}

type storedConfig struct {
	CombinedOutput combinedConfig `json:"combinedOutput"`
}
