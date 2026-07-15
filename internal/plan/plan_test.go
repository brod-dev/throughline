package plan

import (
	"bufio"
	"strings"
	"testing"
)

func parse(t *testing.T, src string) *Plan {
	t.Helper()
	p, err := Parse(bufio.NewReader(strings.NewReader(src)))
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	return p
}

func TestParseDuration(t *testing.T) {
	cases := []struct {
		in   string
		want int
		ok   bool
	}{
		{"3d", 3, true},
		{"5", 5, true},
		{"2w", 14, true},
		{"1.5w", 11, true}, // 10.5 -> round 11 (round half away from zero)
		{"0d", 0, true},
		{" 4 d ", 4, true}, // lenient: surrounding spaces tolerated
		{"", 0, false},
		{"-2d", 0, false},
		{"abc", 0, false},
	}
	for _, c := range cases {
		got, err := ParseDuration(c.in)
		if c.ok && err != nil {
			t.Errorf("ParseDuration(%q) unexpected error %v", c.in, err)
		}
		if !c.ok && err == nil {
			t.Errorf("ParseDuration(%q) expected error, got %d", c.in, got)
		}
		if c.ok && got != c.want {
			t.Errorf("ParseDuration(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestParseLineForms(t *testing.T) {
	p := parse(t, `
# comment line
Design mockups: 3d
Backend API: 5d after Design mockups
Frontend: 4d after Design mockups
Integration: 2d after Backend API, Frontend
`)
	if len(p.Tasks) != 4 {
		t.Fatalf("got %d tasks, want 4", len(p.Tasks))
	}
	if p.Tasks[0].Name != "Design mockups" || p.Tasks[0].Duration != 3 {
		t.Errorf("bad first task: %+v", p.Tasks[0])
	}
	integ := p.Tasks[3]
	if len(integ.Deps) != 2 || integ.Deps[0] != "Backend API" || integ.Deps[1] != "Frontend" {
		t.Errorf("multi-word deps not split correctly: %v", integ.Deps)
	}
}

func TestParseErrors(t *testing.T) {
	bad := []string{
		"no colon here",
		": 3d",
		"Task: nonsense",
	}
	for _, src := range bad {
		if _, err := Parse(bufio.NewReader(strings.NewReader(src))); err == nil {
			t.Errorf("expected parse error for %q", src)
		}
	}
}

func TestScheduleCPM(t *testing.T) {
	p := parse(t, `
A: 3d
B: 2d after A
C: 4d after A
D: 0d after B, C
`)
	res, err := p.Schedule()
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 7 {
		t.Errorf("total = %d, want 7", res.Total)
	}
	want := map[string]struct {
		es, ef, slack int
		crit          bool
	}{
		"A": {0, 3, 0, true},
		"B": {3, 5, 2, false},
		"C": {3, 7, 0, true},
		"D": {7, 7, 0, true},
	}
	for _, task := range res.Tasks {
		w := want[task.Name]
		if task.ES != w.es || task.EF != w.ef || task.Slack != w.slack || task.Critical != w.crit {
			t.Errorf("%s = ES%d EF%d slack%d crit%v, want ES%d EF%d slack%d crit%v",
				task.Name, task.ES, task.EF, task.Slack, task.Critical, w.es, w.ef, w.slack, w.crit)
		}
	}
	if strings.Join(res.CriticalPath, ",") != "A,C,D" {
		t.Errorf("critical path = %v, want [A C D]", res.CriticalPath)
	}
}

func TestParallelIndependent(t *testing.T) {
	// Two independent chains; project length is the longer one.
	p := parse(t, `
Short: 2d
Long: 6d
`)
	res, err := p.Schedule()
	if err != nil {
		t.Fatal(err)
	}
	if res.Total != 6 {
		t.Errorf("total = %d, want 6", res.Total)
	}
	for _, task := range res.Tasks {
		if task.Name == "Short" && task.Slack != 4 {
			t.Errorf("Short slack = %d, want 4", task.Slack)
		}
	}
}

func TestCycleDetected(t *testing.T) {
	p := parse(t, `
A: 1d after B
B: 1d after A
`)
	if _, err := p.Schedule(); err == nil {
		t.Error("expected circular dependency error")
	}
}

func TestUnknownDep(t *testing.T) {
	p := parse(t, "A: 1d after Ghost\n")
	if _, err := p.Schedule(); err == nil {
		t.Error("expected unknown-dependency error")
	}
}

func TestDuplicateTask(t *testing.T) {
	p := parse(t, "A: 1d\nA: 2d\n")
	if _, err := p.Schedule(); err == nil {
		t.Error("expected duplicate-task error")
	}
}

func TestSelfDependency(t *testing.T) {
	p := parse(t, "A: 1d after A\n")
	if _, err := p.Schedule(); err == nil {
		t.Error("expected self-dependency error")
	}
}

func TestEmptyPlan(t *testing.T) {
	p := parse(t, "# just a comment\n\n")
	if _, err := p.Schedule(); err == nil {
		t.Error("expected error scheduling empty plan")
	}
}

func TestCaseInsensitiveDeps(t *testing.T) {
	p := parse(t, "Groundwork: 2d\nBuild: 3d after groundwork\n")
	res, err := p.Schedule()
	if err != nil {
		t.Fatalf("deps should match case-insensitively: %v", err)
	}
	if res.Total != 5 {
		t.Errorf("total = %d, want 5", res.Total)
	}
}
