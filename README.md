<p align="center">
  <img src="logo.svg" width="96" alt="throughline logo">
</p>

<h1 align="center">throughline</h1>

<p align="center"><em>Plan a project in plain text. See what you can't afford to slip.</em></p>

---

**throughline** turns a short, human-readable list of tasks and dependencies into a real schedule: it computes the **critical path** (the chain of work that decides your finish date), shows how much slack every other task has, and draws a color-coded Gantt chart — all offline, in your terminal, in under a second.

![throughline in action](screenshot.png)

## Why

Full project tools want accounts, boards, drag-and-drop, and a monthly fee just to answer one question: *if this task slips, does the whole project slip?* throughline answers that from a text file you can keep in the repo, diff in a PR, and read a year from now.

## Who it's for

- Freelancers and small studios scoping a piece of client work
- Indie makers and founders planning a launch
- Anyone who thinks in a text editor and wants the schedule to live next to the work

## Install

```sh
git clone https://github.com/brod-dev/throughline.git
cd throughline
go build -o throughline .
```

That produces a single self-contained binary. Move it anywhere on your `PATH`.

## Use it

Write a plan — one task per line, `Name: duration [after prerequisites]`:

```
# launch.tl
Research:        3d
Wireframes:      2d after Research
Copywriting:     4d after Research
Visual design:   3d after Wireframes
Build frontend:  5d after Visual design, Copywriting
Set up hosting:  1d
Launch:          0d after Build frontend, Set up hosting
```

Then run it:

```sh
throughline launch.tl
```

Durations take `d` (days) or `w` (weeks). A zero-day task is a **milestone**. The `after` clause is optional — leave it off for work that can start immediately.

### Handy flags

| Flag | What it does |
| --- | --- |
| `--start 2026-08-03` | Map day offsets to real calendar dates |
| `--json` | Emit the full schedule as JSON for scripting |
| `--width 60` | Widen or narrow the Gantt chart |
| `--no-color` | Plain output (also respects `NO_COLOR`) |

Pipe a plan in from anywhere:

```sh
cat launch.tl | throughline -
```

## What the colors mean

Color carries information, not decoration:

- **Terracotta** — tasks on the critical path. Slip one and the whole project slips.
- **Teal** — tasks with slack. The faint blocks after the bar show exactly how many days each can drift before it becomes critical.
- **Gold diamond** — a milestone.

## Features

- Critical Path Method scheduling: earliest/latest start and finish, and free slack for every task
- Color-coded schedule table and a scaled ASCII Gantt chart
- Real calendar dates with `--start`
- JSON output for piping into other tools
- Clear errors for circular dependencies, unknown prerequisites, and duplicate tasks
- Reads from a file or stdin; no config, no network, no account
- One static binary

## Development

```sh
go test ./...   # run the test suite
go vet ./...
```

## License

MIT — see [LICENSE](LICENSE).
