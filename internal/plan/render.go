package plan

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Palette holds ANSI escape codes. When color is disabled every field is "".
type Palette struct {
	Critical, Slack, Milestone, Muted, Head, Dim, Reset string
}

// NewPalette returns a themed truecolor palette, or a blank one when color is off.
//
// The palette is intentional and functional: warm terracotta marks work that
// cannot slip (the critical path), calm teal marks work with scheduling room,
// and muted gold marks milestones. Neutrals are warm grey, not pure white.
func NewPalette(color bool) Palette {
	if !color {
		return Palette{}
	}
	return Palette{
		Critical:  "\x1b[38;2;199;97;64m",   // terracotta
		Slack:     "\x1b[38;2;74;144;133m",  // teal
		Milestone: "\x1b[38;2;181;140;58m",  // muted gold
		Muted:     "\x1b[38;2;140;131;120m", // warm grey
		Head:      "\x1b[1m\x1b[38;2;58;54;50m",
		Dim:       "\x1b[38;2;176;168;158m",
		Reset:     "\x1b[0m",
	}
}

func (t *Task) color(p Palette) string {
	switch {
	case t.IsMilestone():
		return p.Milestone
	case t.Critical:
		return p.Critical
	default:
		return p.Slack
	}
}

func pad(s string, w int) string {
	if n := w - len([]rune(s)); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

func dayLabel(offset int, start *time.Time) string {
	if start != nil {
		return start.AddDate(0, 0, offset).Format("Jan 2")
	}
	return fmt.Sprintf("day %d", offset+1)
}

// RenderTable prints the schedule as an aligned, color-coded table.
func RenderTable(sb *strings.Builder, res *Result, p Palette, start *time.Time) {
	nameW := len("Task")
	for _, t := range res.Tasks {
		if l := len([]rune(t.Name)); l > nameW {
			nameW = l
		}
	}
	if nameW > 32 {
		nameW = 32
	}
	startW := len("Start")
	for _, t := range res.Tasks {
		if l := len(dayLabel(t.ES, start)); l > startW {
			startW = l
		}
	}

	header := fmt.Sprintf("  %s   %s   %s   %s   %s",
		pad("Task", nameW), pad("Start", startW), pad("Finish", startW), pad("Work", 5), "Slack")
	fmt.Fprintf(sb, "%s%s%s\n", p.Head, header, p.Reset)
	fmt.Fprintf(sb, "%s  %s%s\n", p.Muted, strings.Repeat("─", len([]rune(header))-1), p.Reset)

	for _, t := range res.Tasks {
		mark := "•"
		if t.IsMilestone() {
			mark = "◆"
		}
		name := t.Name
		if len([]rune(name)) > nameW {
			name = string([]rune(name)[:nameW-1]) + "…"
		}
		startCell := dayLabel(t.ES, start)
		var finishCell, workCell, slackCell string
		if t.IsMilestone() {
			finishCell = "—"
			workCell = "—"
		} else {
			endOff := t.EF - 1
			finishCell = dayLabel(endOff, start)
			workCell = fmt.Sprintf("%dd", t.Duration)
		}
		if t.Critical {
			slackCell = "critical"
		} else {
			slackCell = fmt.Sprintf("%dd free", t.Slack)
		}
		clr := t.color(p)
		fmt.Fprintf(sb, "%s%s%s %s%s%s   %s%s%s   %s%s%s   %s%s%s   %s%s%s\n",
			clr, mark, p.Reset,
			clr, pad(name, nameW), p.Reset,
			p.Dim, pad(startCell, startW), p.Reset,
			p.Dim, pad(finishCell, startW), p.Reset,
			p.Muted, pad(workCell, 5), p.Reset,
			clr, slackCell, p.Reset)
	}
}

// RenderGantt prints a scaled ASCII Gantt chart. Solid bars show scheduled work;
// faint blocks after a bar show that task's free slack (how far it can slip).
func RenderGantt(sb *strings.Builder, res *Result, p Palette, width int) {
	if res.Total <= 0 {
		width = 0
	}
	nameW := len("")
	for _, t := range res.Tasks {
		if l := len([]rune(t.Name)); l > nameW {
			nameW = l
		}
	}
	if nameW > 24 {
		nameW = 24
	}
	scale := 1.0
	if res.Total > 0 {
		scale = float64(width) / float64(res.Total)
	}
	cell := func(days int) int { return int(math.Round(float64(days) * scale)) }

	// Axis ruler.
	axis := []rune(strings.Repeat("─", width+1))
	labels := make([]rune, width+2)
	for i := range labels {
		labels[i] = ' '
	}
	for _, frac := range []float64{0, 0.25, 0.5, 0.75, 1.0} {
		day := int(math.Round(frac * float64(res.Total)))
		pos := cell(day)
		if pos >= 0 && pos < len(axis) {
			axis[pos] = '┼'
			lbl := []rune(fmt.Sprintf("%d", day))
			for j, r := range lbl {
				if pos+j < len(labels) {
					labels[pos+j] = r
				}
			}
		}
	}
	pref := strings.Repeat(" ", nameW)
	fmt.Fprintf(sb, "%s%s %s%s\n", p.Muted, pref, string(axis), p.Reset)
	fmt.Fprintf(sb, "%s%s %s%s\n", p.Dim, pref, string(labels), p.Reset)

	for _, t := range res.Tasks {
		lead := cell(t.ES)
		barLen := cell(t.Duration)
		if barLen < 1 && !t.IsMilestone() {
			barLen = 1
		}
		slackLen := cell(t.Slack)
		clr := t.color(p)

		name := t.Name
		if len([]rune(name)) > nameW {
			name = string([]rune(name)[:nameW-1]) + "…"
		}
		var bar strings.Builder
		bar.WriteString(strings.Repeat(" ", lead))
		if t.IsMilestone() {
			bar.WriteString(clr + "◆" + p.Reset)
		} else {
			bar.WriteString(clr + strings.Repeat("█", barLen) + p.Reset)
			if slackLen > 0 {
				bar.WriteString(p.Muted + strings.Repeat("░", slackLen) + p.Reset)
			}
		}
		fmt.Fprintf(sb, "%s%s%s %s\n", clr, pad(name, nameW), p.Reset, bar.String())
	}
}

// RenderSummary prints a one-glance footer.
func RenderSummary(sb *strings.Builder, res *Result, p Palette, start *time.Time) {
	unit := "days"
	if res.Total == 1 {
		unit = "day"
	}
	finish := ""
	if start != nil {
		finish = fmt.Sprintf(" — wraps %s", start.AddDate(0, 0, res.Total-1).Format("Mon Jan 2, 2006"))
	}
	fmt.Fprintf(sb, "%sProject runs %d %s%s%s\n", p.Head, res.Total, unit, finish, p.Reset)
	if len(res.CriticalPath) > 0 {
		fmt.Fprintf(sb, "%sCritical path: %s%s%s\n",
			p.Muted, p.Critical, strings.Join(res.CriticalPath, " → "), p.Reset)
	}
}
