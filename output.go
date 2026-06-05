package main

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Output struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class"`
	Alt     string `json:"alt"`
}

func renderOutput(state State, cfg Config) string {
	elapsed := state.Total - state.Remaining
	ratio := float64(elapsed) / float64(state.Total)
	filled := int(ratio * float64(cfg.BarLength))
	bar := strings.Repeat("█", filled) + strings.Repeat("░", cfg.BarLength-filled)

	mins := int(state.Remaining.Minutes())
	secs := int(state.Remaining.Seconds()) % 60
	timeStr := fmt.Sprintf("%02d:%02d", mins, secs)

	class := string(state.Phase)
	if state.Pause {
		class = "paused"
	}

	out := Output{
		Text:    fmt.Sprintf("󰔟 %s %s", timeStr, bar),
		Tooltip: renderTooltip(state, cfg),
		Class:   class,
		Alt:     class,
	}
	bytes, _ := json.Marshal(out)
	return string(bytes)
}

func renderTooltip(state State, cfg Config) string {
	paused := ""
	if state.Pause {
		paused = "\n⏸ paused"
	}

	return fmt.Sprintf("%s · round %d/%d\n%d pomodoros completed%s", state.Phase, state.Round, cfg.Rounds, state.Completed, paused)
}
