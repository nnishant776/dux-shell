package audio

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/duxlabs-dev/dux-shell/core/internal/log"
)

type pwObject struct {
	ID   int    `json:"id"`
	Type string `json:"type"`
	Info struct {
		Props map[string]any `json:"props"`
	} `json:"info"`
}

// leftoverPIDs lists the pipewire processes that own a combined sink. The
// pids come from the live graph, so a reused pid can never be picked.
func leftoverPIDs(dump []byte) []int {
	var objs []pwObject
	if err := json.Unmarshal(dump, &objs); err != nil {
		return nil
	}
	clients := map[int]map[string]any{}
	for _, o := range objs {
		if o.Type == "PipeWire:Interface:Client" {
			clients[o.ID] = o.Info.Props
		}
	}
	var pids []int
	for _, o := range objs {
		if o.Type != "PipeWire:Interface:Node" || o.Info.Props["node.name"] != CombinedNodeName {
			continue
		}
		clientID, ok := o.Info.Props["client.id"].(float64)
		if !ok {
			continue
		}
		client := clients[int(clientID)]
		binary, _ := client["application.process.binary"].(string)
		pid, ok := client["pipewire.sec.pid"].(float64)
		if !ok || pid <= 1 || !strings.Contains(filepath.Base(binary), "pipewire") || slices.Contains(pids, int(pid)) {
			continue
		}
		pids = append(pids, int(pid))
	}
	return pids
}

// stopLeftovers ends combined sinks a dms that did not shut down cleanly left
// running, so a new one never appears next to them.
func stopLeftovers() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	dump, err := exec.CommandContext(ctx, "pw-dump").Output()
	if err != nil {
		log.Warnf("audio: can't check for a leftover combined output: %v", err)
		return
	}
	for _, pid := range leftoverPIDs(dump) {
		proc, err := os.FindProcess(pid)
		if err != nil {
			continue
		}
		log.Infof("audio: stopping a leftover combined output (pid %d)", pid)
		_ = proc.Signal(syscall.SIGTERM)
	}
}
