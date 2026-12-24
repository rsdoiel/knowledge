package cli

import (
	"os"
	"testing"
)

// Q quits from any screen; while text is being typed it is a capital Q.

func TestQuitAll_QQuitsFromScreens(t *testing.T) {
	for name, keys := range map[string][]rune{"projects": nil, "observations": {'\r'}, "plans": {'\r', 'p'}} {
		t.Run(name, func(t *testing.T) {
			m := newProjectFS(t).openProject(t)
			if name == "projects" {
				m, _ = press(t, m, ch('q'))
			} else if len(keys) == 2 {
				m, _ = press(t, m, ch('p'))
			}
			if _, cmd := press(t, m, ch('Q')); !isQuit(cmd) {
				t.Errorf("Q on %s did not quit (state %s)", name, viewStateNames[m.state])
			}
		})
	}
}

func TestQuitAll_QIsTextWhileTyping(t *testing.T) {
	for name, open := range map[string]rune{"filter": '/', "command line": ':'} {
		t.Run(name, func(t *testing.T) {
			m := newProjectFS(t).openProject(t)
			m, _ = press(t, m, ch(open))
			m, cmd := press(t, m, ch('Q'))
			if isQuit(cmd) || m.quitting {
				t.Errorf("Q quit while typing in the %s", name)
			}
		})
	}
}

func TestQuitAll_OnTheDiffScreenTheEditIsKept(t *testing.T) {
	m, root := editedDraft(t)
	before, _ := os.ReadFile(realPath(root, "0001"))
	if _, cmd := press(t, m, ch('Q')); !isQuit(cmd) {
		t.Fatal("Q did not quit")
	}
	wantKept(t, keptPath(root, ".edited"))
	if now, _ := os.ReadFile(realPath(root, "0001")); string(now) != string(before) {
		t.Error("the record changed")
	}
}
