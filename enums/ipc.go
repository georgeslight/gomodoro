package enums

type Command string

const (
	CmdToggle       Command = "toggle"
	CmdStart        Command = "start"
	CmdStop         Command = "stop"
	CmdReset        Command = "reset"
	CmdSkip         Command = "skip"
	CmdStatus       Command = "status"
	CmdSetWork      Command = "set-work"
	CmdSetBreak     Command = "set-break"
	CmdSetLongBreak Command = "set-long-break"
	CmdSetRounds    Command = "set-rounds"
)
