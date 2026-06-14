package main

import (
	"os/exec"
)

type Notification struct {
	Title string
	Body  string
}

var (
	NotBreak     = Notification{Title: "Break Time", Body: "Take a Break Now!"}
	NotWork      = Notification{Title: "Work Time", Body: "Back to focus!"}
	NotLongBreak = Notification{Title: "Long Break", Body: "Long break earned!"}
	NotStart     = Notification{Title: "Started", Body: "Timer running!"}
)

func notify(n Notification) {
	exec.Command("notify-send", n.Title, n.Body).Run()
}
