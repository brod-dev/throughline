// throughline — a plain-text project planner.
//
// Feed it a short list of tasks and their dependencies and it computes the
// critical path (the sequence that sets your finish date) and draws an ASCII
// Gantt chart, all offline in your terminal.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"throughline/internal/plan"
)

const version = "1.0.0"

const sample = `# Save as launch.tl, then:  throughline launch.tl
Research:        3d
Wireframes:      2d after Research
Copywriting:     4d after Research
Visual design:   3d after Wireframes
Build frontend:  5d after Visual design, Copywriting
Set up hosting:  1d
Launch:          0d after Build frontend, Set up hosting
`

func main() {
	var (
		noColor bool
		asJSON  bool
		startS  string
		width   int
		showVer bool
	)
	flag.BoolVar(&noColor, "no-color", false, "disable colored output")
	flag.BoolVar(&asJSON, "json", false, "emit the schedule as JSON")
	flag.StringVar(&startS, "start", "", "project start date (YYYY-MM-DD) to show real dates")
	flag.IntVar(&width, "width", 46, "width of the Gantt chart in columns")
	flag.BoolVar(&showVer, "version", false, "print version and exit")
	flag.Usage = usage
	flag.Parse()

	if showVer {
		fmt.Println("throughline", version)
		return
	}

	in, name, err := openInput(flag.Args())
	if err != nil {
		fatal(err.Error())
	}
	defer in.Close()

	p, err := plan.Parse(bufio.NewReader(in))
	if err != nil {
		fatal(err.Error())
	}
	if len(p.Tasks) == 0 {
		emptyState(name)
		return
	}
	res, err := p.Schedule()
	if err != nil {
		fatal(err.Error())
	}

	var start *time.Time
	if startS != "" {
		t, err := time.Parse("2006-01-02", startS)
		if err != nil {
			fatal(fmt.Sprintf("invalid --start date %q (want YYYY-MM-DD)", startS))
		}
		start = &t
	}

	if asJSON {
		emitJSON(res, start)
		return
	}

	color := !noColor && os.Getenv("NO_COLOR") == "" && isTerminal(os.Stdout)
	pal := plan.NewPalette(color)
	var sb strings.Builder
	title := "throughline"
	if name != "" {
		title += "  ·  " + name
	}
	fmt.Fprintf(&sb, "\n%s%s%s\n\n", pal.Head, title, pal.Reset)
	plan.RenderTable(&sb, res, pal, start)
	sb.WriteString("\n")
	plan.RenderGantt(&sb, res, pal, width)
	sb.WriteString("\n")
	plan.RenderSummary(&sb, res, pal, start)
	fmt.Print(sb.String())
}

func openInput(args []string) (*os.File, string, error) {
	if len(args) == 0 || args[0] == "-" {
		return os.Stdin, "", nil
	}
	f, err := os.Open(args[0])
	if err != nil {
		return nil, "", fmt.Errorf("cannot open %s: %v", args[0], err)
	}
	return f, args[0], nil
}

type jsonTask struct {
	Name      string   `json:"name"`
	Duration  int      `json:"duration_days"`
	Deps      []string `json:"depends_on,omitempty"`
	Start     int      `json:"earliest_start"`
	Finish    int      `json:"earliest_finish"`
	Slack     int      `json:"slack_days"`
	Critical  bool     `json:"critical"`
	StartDate string   `json:"start_date,omitempty"`
}

func emitJSON(res *plan.Result, start *time.Time) {
	out := struct {
		TotalDays    int        `json:"total_days"`
		CriticalPath []string   `json:"critical_path"`
		Tasks        []jsonTask `json:"tasks"`
	}{TotalDays: res.Total, CriticalPath: res.CriticalPath}
	for _, t := range res.Tasks {
		jt := jsonTask{
			Name: t.Name, Duration: t.Duration, Deps: t.Deps,
			Start: t.ES, Finish: t.EF, Slack: t.Slack, Critical: t.Critical,
		}
		if start != nil {
			jt.StartDate = start.AddDate(0, 0, t.ES).Format("2006-01-02")
		}
		out.Tasks = append(out.Tasks, jt)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(out)
}

func usage() {
	fmt.Fprintf(os.Stderr, `throughline %s — plain-text critical-path planner

Usage:
  throughline [flags] <plan-file>
  throughline [flags] -            read the plan from stdin

Plan format (one task per line):
  Task name: 3d after Other task, Another task

Durations accept d (days) or w (weeks); "after" is optional.

Flags:
`, version)
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\nExample plan:\n%s\n", sample)
}

func emptyState(name string) {
	where := "your plan"
	if name != "" {
		where = name
	}
	fmt.Printf("No tasks found in %s.\n\nStart with something like:\n\n%s\n", where, sample)
}

func isTerminal(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func fatal(msg string) {
	fmt.Fprintln(os.Stderr, "throughline: "+msg)
	os.Exit(1)
}
