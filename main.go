package main

import (
	"flag"
	"strings"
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
	if len(flag.Args()) == 0 {
		runDaemon(cfg)
	} else {
		runClient(strings.Join(flag.Args(), " "))
	}
}

func parseFlags() Config {
	work := flag.Int("work", 50, "work minutes")
	brk := flag.Int("break", 10, "break minutes")
	longBrk := flag.Int("long-break", 30, "long break minutes")
	rounds := flag.Int("rounds", 2, "pomodoro rounds to do")
	barLength := flag.Int("bar-length", 25, "defines the length of the status bar")
	persist := flag.Bool("persist", false, "persist state across restarts")

	flag.Parse()

	return Config{
		WorkDur:      time.Duration(*work) * time.Minute,
		BreakDur:     time.Duration(*brk) * time.Minute,
		LongBreakDur: time.Duration(*longBrk) * time.Minute,
		Rounds:       *rounds,
		BarLength:    *barLength,
		Persist:      *persist,
	}
}
