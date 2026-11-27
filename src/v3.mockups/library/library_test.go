package v3mockup

import "testing"

func TestLibrary(t *testing.T) {

	m = NewStatemachine(
		Label("Bibliothek"),

		Label("Buch"),

		States("Im Regal", "Im Magazin", "Ausgeliehen", "Geprüft", "Ausgeschieden"),

		Transition("Im Regal", "Ausgeliehen", Trigger("ausleihen")),

		Choice(
			Label(prüfen),
			Effect(inspect),
			Transition("Im Magazin", "Im Regal", Guard("ok")),
			Transition("Im Magazin", "Beschädigt", Guard("nicht ok")),
		),
	)

	RenderDot(m, "library.dot")
	RenderSVG(m, "library.svg")
}

func inspect() string {

	if book.condition == "ok" {
		return "ok"
	}

	return "nicht ok"
}
