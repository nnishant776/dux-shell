package audio

import (
	"encoding/json"
	"os/exec"
	"strconv"
	"time"
)

type pulseObject struct {
	Index int    `json:"index"`
	Name  string `json:"name"`
	Sink  int    `json:"sink"`
}

func pactlList(kind string) ([]pulseObject, error) {
	out, err := exec.Command("pactl", "-f", "json", "list", kind).Output()
	if err != nil {
		return nil, err
	}
	var objs []pulseObject
	err = json.Unmarshal(out, &objs)
	return objs, err
}

func combinedSinkIndex() (int, bool) {
	sinks, err := pactlList("sinks")
	if err != nil {
		return 0, false
	}
	for _, s := range sinks {
		if s.Name == CombinedNodeName {
			return s.Index, true
		}
	}
	return 0, false
}

// Restarting removes the sink for a moment and the session manager moves
// its streams elsewhere; these are noted before and moved back after.
func streamsOnCombined() []int {
	if _, err := exec.LookPath("pactl"); err != nil {
		return nil
	}
	sink, ok := combinedSinkIndex()
	if !ok {
		return nil
	}
	inputs, err := pactlList("sink-inputs")
	if err != nil {
		return nil
	}
	var streams []int
	for _, in := range inputs {
		if in.Sink == sink {
			streams = append(streams, in.Index)
		}
	}
	return streams
}

func moveToCombined(streams []int) {
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if _, ok := combinedSinkIndex(); ok {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	for _, s := range streams {
		_ = exec.Command("pactl", "move-sink-input", strconv.Itoa(s), CombinedNodeName).Run()
	}
}
