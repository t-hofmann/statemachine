package v3mockup

import "testing"

func TestLibrary(t *testing.T) {

	book = NewBook() // only inspect function is mocked, see below

	m = NewStateMachine(
		Label("Bibliothek"),

		Label("Buch"),

		States("Im Regal", "Im Magazin", "Ausgeliehen", "Geprüft", "Ausgeschieden"),

		Transition("Im Regal", "Ausgeliehen", Trigger("ausleihen")),

		Choice(
			Label("prüfen"),
			ChoiceFn(book.inspect),
			Transition("Im Magazin", "Im Regal", Guard("ok")),
			Transition("Im Magazin", "Beschädigt", Guard("nicht ok")),
		),
	)

	// render/export to DOT and SVG
	RenderDot(m, "library.dot")
	RenderSVG(m, "library.svg")
}

// connection between Choice and guarded transitions via returned string
func (b Book) inspect() string {

	if b.condition == "ok" {
		return "ok"
	}

	return "nicht ok"
}
