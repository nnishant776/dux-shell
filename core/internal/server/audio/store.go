package audio

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"

	"github.com/duxlabs-dev/dux-shell/core/internal/log"
	"github.com/duxlabs-dev/dux-shell/core/internal/utils"
)

func ConfigPath() string {
	return filepath.Join(utils.XDGConfigHome(), "dms", "audio.json")
}

func combinedConfPath() string {
	return filepath.Join(utils.RuntimeDir(), "dms-combined-output.conf")
}

func defaultConfig() storedConfig {
	return storedConfig{CombinedOutput: combinedConfig{Enabled: true, Members: []Member{}}}
}

func loadConfig(path string) storedConfig {
	cfg := defaultConfig()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg
	}
	if err == nil {
		err = json.Unmarshal(data, &cfg)
	}
	if err != nil {
		log.Warnf("audio: ignoring %s: %v", path, err)
		return defaultConfig()
	}
	valid := []Member{}
	for _, m := range cfg.CombinedOutput.Members {
		if validName(m.Name) {
			valid = append(valid, m)
		}
	}
	cfg.CombinedOutput.Members = valid
	return cfg
}

func saveConfig(path string, cfg storedConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, append(data, '\n'))
}

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o644); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
