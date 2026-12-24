package cli

import (
	"os"
	"strings"
	"testing"
)

// The Plans tab also lists the Markdown files under design/ and plans/ that are
// not records (knowledge issue #7).

const (
	plainPlanRel   = "plans/20261211-import-plan.md"
	plainPlan      = "# Plan: bookmark import\n\nPhase one.\n"
	plainDesignRel = "design/search-design.md"
	plainDesign    = "---\ntitle: \"Search design\"\nstatus: draft\n---\n\nText.\n"
)

// plansWithPlainFiles is the Plans tab of alpha with two files that are not records.
func plansWithPlainFiles(t *testing.T) (projectFS, *tuiModel) {
	t.Helper()
	p := newProjectFS(t)
	p.write(t, plainPlanRel, plainPlan)
	p.write(t, plainDesignRel, plainDesign)
	p.write(t, "plans/index.md", "# Index\n")
	m := p.openProject(t)
	m, _ = press(t, m, ch('p'))
	return p, m
}

func selectPlanFile(t *testing.T, m *tuiModel, rel string) {
	t.Helper()
	for i, it := range m.planList.Items() {
		if f, ok := it.(planFileItem); ok && strings.HasSuffix(f.d.Path, rel) {
			m.planList.Select(i)
			return
		}
	}
	t.Fatalf("%s is not on the Plans tab", rel)
}

func TestPlanFiles_TheTabListsFilesThatAreNotRecords(t *testing.T) {
	_, m := plansWithPlainFiles(t)
	v := m.View().Content
	for _, want := range []string{"A design brief", "A plan", "Plan: bookmark import", "Search design", "not a record", "Plans (4)"} {
		if !strings.Contains(v, want) {
			t.Errorf("the Plans tab lacks %q:\n%s", want, v)
		}
	}
	if n := len(m.planList.Items()); n != 4 {
		t.Errorf("%d rows, want 4: each record once and index.md left out", n)
	}
}

func TestPlanFiles_EnterReadsOne(t *testing.T) {
	fakePagerSeam(t)
	_, m := plansWithPlainFiles(t)
	t.Setenv("KB_PAGER", "")
	t.Setenv("PATH", t.TempDir())
	selectPlanFile(t, m, plainPlanRel)
	m, _ = press(t, m, keyEnter)
	if m.state != viewText || !strings.Contains(m.View().Content, "Phase one.") {
		t.Errorf("state %s; want the file in the viewer:\n%s", viewStateNames[m.state], m.View().Content)
	}
}

func TestPlanFiles_EEditsOneAndIngestsNothing(t *testing.T) {
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "stand-in-editor")
	p, m := plansWithPlainFiles(t)
	fakeDraftEditor(t, func(call int, path string) { amendFile(t, path, "Phase one.", "Phase one, amended.") })
	records, documents := rowCounts(t, p.kb)
	selectPlanFile(t, m, plainPlanRel)
	m, cmd := press(t, m, ch('e'))
	if cmd == nil {
		t.Fatalf("e did not start the editor: %q", m.notice)
	}
	next, _ := m.Update(cmd())
	m = next.(*tuiModel)
	m, _ = press(t, m, ch('y'))
	if got, _ := os.ReadFile(p.path(plainPlanRel)); !strings.Contains(string(got), "amended") {
		t.Errorf("the file was not updated: %q (notice %q)", got, m.notice)
	}
	if r, d := rowCounts(t, p.kb); r != records || d != documents {
		t.Errorf("rows changed from %d/%d to %d/%d: a plain file is not ingested", records, documents, r, d)
	}
	if m.state != viewPlans {
		t.Errorf("state = %s, want the Plans tab", viewStateNames[m.state])
	}
	if it, ok := m.planList.SelectedItem().(planFileItem); !ok || !strings.HasSuffix(it.d.Path, plainPlanRel) {
		t.Errorf("the edited file is not selected afterwards")
	}
}

func TestPlanFiles_TheRecordKeysSayItIsNotARecord(t *testing.T) {
	_, m := plansWithPlainFiles(t)
	selectPlanFile(t, m, plainPlanRel)
	for _, k := range []rune{'s', 'u', 'l', 'd'} {
		m.notice = ""
		m, _ = press(t, m, ch(k))
		if m.state != viewPlans || !strings.Contains(m.notice, "not a record") {
			t.Errorf("%c: state %s, notice %q", k, viewStateNames[m.state], m.notice)
		}
	}
}

func TestPlanFiles_DatedNamesComeFirstNewestAtTheTop(t *testing.T) {
	p, _ := plansWithPlainFiles(t)
	p.write(t, "plans/20261101-older-plan.md", "# Older plan\n")
	m := p.openProject(t)
	m, _ = press(t, m, ch('p'))
	var got []string
	for _, it := range m.planList.Items() {
		if f, ok := it.(planFileItem); ok {
			got = append(got, f.d.Title)
		}
	}
	want := "Plan: bookmark import|Older plan|Search design"
	if strings.Join(got, "|") != want {
		t.Errorf("order = %q, want %q", strings.Join(got, "|"), want)
	}
}
