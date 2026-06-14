package main

import (
	"time"

	"codeberg.org/ligeros/gomodoro/enums"
)

// TODO - make a difference between ROUNDS and GOMODOROS -> 1 GOMODORO is when completed x ROUNDS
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
		Pause:     true,
	}
}

// transitions to next phase when timer expires or skip command received
func advancePhase(state *State, cfg Config) {
	switch state.Phase {
	case enums.PhaseWork:
		state.Completed++
		if state.Round == cfg.Rounds {
			notify(NotLongBreak)
			state.Phase = enums.PhaseLongBreak
			state.Remaining = cfg.LongBreakDur
		} else {
			notify(NotBreak)
			state.Phase = enums.PhaseBreak
			state.Remaining = cfg.BreakDur
		}
	case enums.PhaseBreak:
		notify(NotWork)
		state.Round++
		state.Phase = enums.PhaseWork
		state.Remaining = cfg.WorkDur
	case enums.PhaseLongBreak:
		notify(NotWork)
		state.Round = 1
		state.Phase = enums.PhaseWork
		state.Remaining = cfg.WorkDur
	}
	state.Total = state.Remaining
}
