package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

func saveState(state State) {
	createDir()
	bytes, _ := json.Marshal(state)
	path, err := getFilePath()
	if err != nil {
		fmt.Fprintf(os.Stderr, "getFilePath() error: %v", err)
	}
	os.WriteFile(filepath.Join(path, "state.json"), bytes, 0600)
}

func loadState() (State, error) {
	path, err := getFilePath()
	if err != nil {
		return State{}, fmt.Errorf("getFilePath() error: %w", err)
	}
	bytes, err := os.ReadFile(filepath.Join(path, "state.json"))
	if err != nil {
		return State{}, fmt.Errorf("os.ReadFile error: %w\n Could not load the saved state.", err)
	}
	var state State
	err = json.Unmarshal(bytes, &state)
	if err != nil {
		return State{}, fmt.Errorf("json.Unmarshal error: %w\n Could not parse the JSON encoded data.", err)
	}
	return state, nil
}

func getFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("os.UserHomeDir() error: %w", err)
	}
	return filepath.Join(home, ".local/share/gomodoro"), nil
}

// TODO - have to call this on app start, not on every persist
func createDir() error {
	filePath, err := getFilePath()
	if err != nil {
		return fmt.Errorf("getFilePath() error: %w", err)
	}
	return os.MkdirAll(filePath, 0755)
}
