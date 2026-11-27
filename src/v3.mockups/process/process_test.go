package process

import "testing"

func TestProcess(t *testing.T) {

	m := NewProcess()

	RenderDot(m, "process.dot")
	RenderSVG(m, "process.svg")
}
