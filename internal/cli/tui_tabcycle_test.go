package cli

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// Tab and Right go to a project's next tab, Shift+Tab and Left to the previous
// one, in the order of the strip, wrapping at both ends.
func TestTabs_TabAndArrowsCycle(t *testing.T) {
	order := []viewState{viewObservations, viewConcepts, viewRecords, viewPlans, viewNotes}
	for _, tc := range []struct {
		name string
		key  tea.KeyPressMsg
		step int
	}{
		{"tab", tea.KeyPressMsg{Code: tea.KeyTab}, 1},
		{"right", tea.KeyPressMsg{Code: tea.KeyRight}, 1},
		{"shift+tab", tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift}, -1},
		{"left", tea.KeyPressMsg{Code: tea.KeyLeft}, -1},
	} {
		m := projectTabs(t)
		at := 0
		for i := 0; i < len(order)+1; i++ {
			m, _ = press(t, m, tc.key)
			at = (at + tc.step + len(order)) % len(order)
			if m.state != order[at] {
				t.Fatalf("%s press %d: %s, want %s", tc.name, i+1, viewStateNames[m.state], viewStateNames[order[at]])
			}
		}
	}
}

// While a filter is being typed the arrows belong to it, not to the tabs.
func TestTabs_ArrowsDoNotLeaveAFilterBeingTyped(t *testing.T) {
	m := projectTabs(t)
	m, _ = press(t, m, ch('/'), ch('x'), tea.KeyPressMsg{Code: tea.KeyRight}, tea.KeyPressMsg{Code: tea.KeyTab})
	if m.state != viewObservations {
		t.Errorf("left the tab while filtering: %s", viewStateNames[m.state])
	}
}

func TestTabs_TheLegendNamesTheArrows(t *testing.T) {
	m := projectTabs(t)
	m, _ = press(t, m, tea.WindowSizeMsg{Width: 140, Height: 30})
	if v := m.View().Content; !strings.Contains(v, "←→ o c r p N tabs") {
		t.Errorf("legend:\n%s", v)
	}
}
