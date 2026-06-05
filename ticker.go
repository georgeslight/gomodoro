package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"codeberg.org/ligeros/gomodoro/enums"
)

func runDaemon(cfg Config) {
	ticker := time.NewTicker(time.Second)
	cmdChan := make(chan string)

	var state State
	if cfg.Persist {
		loaded, err := loadState()
		if err != nil {
			state = initialState(cfg)
		} else {
			state = loaded
		}
	} else {
		state = initialState(cfg)
	}

	go ipcServer(cmdChan) // background goroutine. feeds socket command into main loop

	for {
		select {
		case <-ticker.C:
			if !state.Pause {
				state.Remaining -= time.Second
			}
			if state.Remaining <= 0 {
				advancePhase(&state, cfg) // transition to next phase
			}
			fmt.Println(renderOutput(state, cfg))
			if cfg.Persist {
				saveState(state)
			}
		case cmd := <-cmdChan:
			parts := strings.Fields(cmd)
			if len(parts) == 0 {
				continue
			}
			arg := func() int {
				if len(parts) < 2 {
					return 0
				}
				n, _ := strconv.Atoi(parts[1])
				return n
			}
			switch enums.Command(parts[0]) {
			case enums.CmdToggle:
				state.Pause = !state.Pause
			case enums.CmdReset:
				state = initialState(cfg)
			case enums.CmdSkip:
				advancePhase(&state, cfg)
			case enums.CmdStop:
				os.Exit(0)
			case enums.CmdSetWork:
				cfg.WorkDur = time.Duration(arg()) * time.Minute
				state = initialState(cfg)
			case enums.CmdSetBreak:
				cfg.BreakDur = time.Duration(arg()) * time.Minute
			case enums.CmdSetLongBreak:
				cfg.LongBreakDur = time.Duration(arg()) * time.Minute
			case enums.CmdSetRounds:
				cfg.Rounds = arg()
			}
		}
	}
}
