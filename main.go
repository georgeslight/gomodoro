package main

import (
	"flag"
	"fmt"
	"time"
)

type Config struct {
	WorkDur      time.Duration
	BreakDur     time.Duration
	LongBreakDur time.Duration
	Rounds       int
	BarLength    int
	Persist      bool
}

func main() {
	cfg := parseFlags()
	fmt.Println(cfg)
}

func parseFlags() Config {
	work := flag.Duration("work", 25*time.Minute, "work minutes")
	brk := flag.Duration("break", 5*time.Minute, "break minutes")
	longBrk := flag.Duration("long-break", 15*time.Minute, "long break minutes")
	rounds := flag.Int("rounds", 4, "pomodoro rounds to do")
	barLength := flag.Int("bar-length", 10, "defines the length of the status bar")
	persist := flag.Bool("persist", false, "persist state across restarts")

	flag.Parse()

	return Config{
		WorkDur:      *work,
		BreakDur:     *brk,
		LongBreakDur: *longBrk,
		Rounds:       *rounds,
		BarLength:    *barLength,
		Persist:      *persist,
	}
}
