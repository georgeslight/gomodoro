package main

import (
	"time"

	"codeberg.org/ligeros/gomodoro/enums"
)

type State struct {
	Phase     enums.Phase
	Remaining time.Duration // time left in current phase
	Total     time.Duration // full duration of current phase
	Round     int           // current work done
	Completed int           // total pomodoro rounds done
	Pause     bool
}

func initialState(cfg Config) State {
	return State{
		Phase:     enums.PhaseWork,
		Remaining: cfg.WorkDur,
		Total:     cfg.WorkDur,
		Round:     1,
		Completed: 0,
		Pause:     false,
	}
}
