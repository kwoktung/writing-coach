package state

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type State struct {
	LastLine int `json:"last_line"`
}

func stateFile() string {
	return filepath.Join(BaseDir(), "state.json")
}

func BaseDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", ".write_coach")
}

func Load() (State, error) {
	data, err := os.ReadFile(stateFile())
	if os.IsNotExist(err) {
		return State{}, nil
	}
	if err != nil {
		return State{}, err
	}
	var s State
	return s, json.Unmarshal(data, &s)
}

func Save(s State) error {
	if err := os.MkdirAll(BaseDir(), 0755); err != nil {
		return err
	}
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return os.WriteFile(stateFile(), data, 0644)
}
