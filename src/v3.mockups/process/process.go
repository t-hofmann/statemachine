package media

func NewProcess(id string) (Statemachine, error) {

	return NewStatemachine(

		Label("Process"),

		State("initialized"),
		State("running"),
		State("stopped"),
		State("done"),

		Transitition("initialized", "running",
			Trigger("start"), Effect(start),
		),
		Transitition("initialized", "stopped",
			Trigger("stop"), Effect(stop),
		),
		Transitition("initialized", "done",
			Trigger("quit"), Effect(quit),
		),

		Transitition("running", "running",
			Effect(work),
		),

		Transitition("running", "stopped",
			Trigger("stop"), Effect(stop),
		),
		Transitition("running", "done",
			Trigger("quit"), Effect(quit),
		),

		Transitition("stopped", "running",
			Trigger("start"), Effect(start),
		),
		Transitition("stopped", "done",
			Trigger("quit"), Effect(quit),
		),
	)
}

func start() error { return nil }
func stop() error  { return nil }
func quit() error  { return nil }
