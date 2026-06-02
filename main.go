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
	if len(flag.Args()) == 0 {
		runDaemon(cfg)
	} else {
		fmt.Printf("client mode: %v\n", flag.Args()[0])
	}
}

func parseFlags() Config {
	work := flag.Int("work", 25, "work minutes")
	brk := flag.Int("break", 5, "break minutes")
	longBrk := flag.Int("long-break", 15, "long break minutes")
	rounds := flag.Int("rounds", 4, "pomodoro rounds to do")
	barLength := flag.Int("bar-length", 10, "defines the length of the status bar")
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
