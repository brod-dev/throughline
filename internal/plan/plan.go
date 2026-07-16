// Package plan parses plain-text project specs and schedules them
// using the Critical Path Method (CPM).
package plan

import (
	"bufio"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Task is one unit of work in a project plan.
type Task struct {
	Name     string   // display name, as written
	Duration int      // in whole days (0 = milestone)
	Deps     []string // names of prerequisite tasks
	Order    int      // input order, for stable output

	// Computed by Schedule:
	ES       int  // earliest start (day offset, 0-based)
	EF       int  // earliest finish
	LS       int  // latest start without delaying the project
	LF       int  // latest finish
	Slack    int  // LS - ES (free scheduling room)
	Critical bool // true when Slack == 0
}

// IsMilestone reports whether the task has zero duration.
func (t *Task) IsMilestone() bool { return t.Duration == 0 }

// Plan is a parsed but unscheduled project.
type Plan struct {
	Tasks []*Task
}

// Result is a scheduled project.
type Result struct {
	Tasks        []*Task
	Total        int      // project duration in days
	CriticalPath []string // critical task names in execution order
}

// ParseDuration converts strings like "3d", "2w", "1.5w" or "5" into whole days.
func ParseDuration(s string) (int, error) {
	s = strings.ToLower(strings.TrimSpace(s))
	if s == "" {
		return 0, fmt.Errorf("missing duration")
	}
	unit := 1.0
	switch {
	case strings.HasSuffix(s, "d"):
		s = strings.TrimSuffix(s, "d")
	case strings.HasSuffix(s, "w"):
		s = strings.TrimSuffix(s, "w")
		unit = 7
	}
	f, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil {
		return 0, fmt.Errorf("invalid duration %q", s)
	}
	if f < 0 {
		return 0, fmt.Errorf("duration cannot be negative")
	}
	return int(math.Round(f * unit)), nil
}

func indexWord(hay, word string) int {
	low := strings.ToLower(hay)
	for i := 0; i+len(word) <= len(low); i++ {
		if low[i:i+len(word)] != word {
			continue
		}
		beforeOK := i == 0 || low[i-1] == ' ' || low[i-1] == '\t'
		afterOK := i+len(word) == len(low) || low[i+len(word)] == ' ' || low[i+len(word)] == '\t'
		if beforeOK && afterOK {
			return i
		}
	}
	return -1
}

// Parse reads a project spec. Each non-blank, non-comment line looks like:
//
//	Task name: 3d after Other task, Another task
//
// The duration is required; the "after ..." clause is optional.
func Parse(r *bufio.Reader) (*Plan, error) {
	p := &Plan{}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	line := 0
	for sc.Scan() {
		line++
		raw := strings.TrimSpace(sc.Text())
		if raw == "" || strings.HasPrefix(raw, "#") {
			continue
		}
		colon := strings.Index(raw, ":")
		if colon < 0 {
			return nil, fmt.Errorf("line %d: expected \"Name: duration\", got %q", line, raw)
		}
		name := strings.TrimSpace(raw[:colon])
		if name == "" {
			return nil, fmt.Errorf("line %d: missing task name", line)
		}
		rest := strings.TrimSpace(raw[colon+1:])
		durPart, depPart := rest, ""
		if idx := indexWord(rest, "after"); idx >= 0 {
			durPart = strings.TrimSpace(rest[:idx])
			depPart = strings.TrimSpace(rest[idx+len("after"):])
		}
		dur, err := ParseDuration(durPart)
		if err != nil {
			return nil, fmt.Errorf("line %d (%s): %v", line, name, err)
		}
		var deps []string
		for _, d := range strings.Split(depPart, ",") {
			if d = strings.TrimSpace(d); d != "" {
				deps = append(deps, d)
			}
		}
		p.Tasks = append(p.Tasks, &Task{Name: name, Duration: dur, Deps: deps, Order: len(p.Tasks)})
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return p, nil
}

func key(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// Schedule runs the forward and backward CPM passes and marks the critical path.
func (p *Plan) Schedule() (*Result, error) {
	if len(p.Tasks) == 0 {
		return nil, fmt.Errorf("no tasks")
	}
	byKey := make(map[string]*Task, len(p.Tasks))
	for _, t := range p.Tasks {
		k := key(t.Name)
		if _, dup := byKey[k]; dup {
			return nil, fmt.Errorf("duplicate task %q", t.Name)
		}
		byKey[k] = t
	}
	// Validate dependencies and build adjacency.
	dependents := make(map[string][]string) // dep -> tasks that need it
	indeg := make(map[string]int)
	for _, t := range p.Tasks {
		indeg[key(t.Name)] += 0
		for _, d := range t.Deps {
			dk := key(d)
			if _, ok := byKey[dk]; !ok {
				return nil, fmt.Errorf("task %q depends on unknown task %q", t.Name, d)
			}
			if dk == key(t.Name) {
				return nil, fmt.Errorf("task %q depends on itself", t.Name)
			}
			dependents[dk] = append(dependents[dk], key(t.Name))
			indeg[key(t.Name)]++
		}
	}
	// Kahn topological sort (stable by input order).
	var queue []string
	for _, t := range p.Tasks {
		if indeg[key(t.Name)] == 0 {
			queue = append(queue, key(t.Name))
		}
	}
	var topo []string
	for len(queue) > 0 {
		sort.SliceStable(queue, func(i, j int) bool {
			return byKey[queue[i]].Order < byKey[queue[j]].Order
		})
		n := queue[0]
		queue = queue[1:]
		topo = append(topo, n)
		for _, m := range dependents[n] {
			indeg[m]--
			if indeg[m] == 0 {
				queue = append(queue, m)
			}
		}
	}
	if len(topo) != len(p.Tasks) {
		return nil, fmt.Errorf("plan has a circular dependency")
	}
	// Forward pass.
	total := 0
	for _, k := range topo {
		t := byKey[k]
		t.ES = 0
		for _, d := range t.Deps {
			if ef := byKey[key(d)].EF; ef > t.ES {
				t.ES = ef
			}
		}
		t.EF = t.ES + t.Duration
		if t.EF > total {
			total = t.EF
		}
	}
	// Backward pass.
	for i := len(topo) - 1; i >= 0; i-- {
		t := byKey[topo[i]]
		succ := dependents[topo[i]]
		if len(succ) == 0 {
			t.LF = total
		} else {
			t.LF = math.MaxInt32
			for _, s := range succ {
				if ls := byKey[s].LS; ls < t.LF {
					t.LF = ls
				}
			}
		}
		t.LS = t.LF - t.Duration
		t.Slack = t.LS - t.ES
		t.Critical = t.Slack == 0
	}
	res := &Result{Tasks: p.Tasks, Total: total}
	for _, k := range topo {
		if byKey[k].Critical {
			res.CriticalPath = append(res.CriticalPath, byKey[k].Name)
		}
	}
	return res, nil
}
