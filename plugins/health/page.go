package health

import (
	"runtime"
	"runtime/debug"
	"time"

	"go.laravel.com/lang"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/admin/page"
	"github.com/tungstengo/tungsten/admin/widget"
)

var statusLabels = map[any]string{"ok": "OK", "warn": "Warning", "fail": "Failing"}
var statusTones = map[any]string{"ok": "positive", "warn": "warning", "fail": "danger"}

func (p *Plugin) page() page.Page {
	return page.New("health", "System health").Group("System").Icon("activity").
		Description("Whether what the app depends on works, checked now.").
		Can(p.allowed).
		Blocks(
			page.Widgets(
				widget.NewStat("Checks passing", p.passing),
				widget.NewStat("Memory in use", memory),
				widget.NewStat("Up for", uptime),
				widget.NewStat("Goroutines", goroutines).DownIsGood(),
			),
			page.Table("Checks", p.checkRows).With(
				column.Text("check").Label("Check"),
				column.Badge("status").Label("Status").Map(statusLabels).Tones(statusTones),
				column.Text("detail").Label("Result"),
				column.Number("ms").Label("ms"),
			),
			page.Table("The running app", runtimeRows).With(
				column.Text("name").Label("Item"),
				column.Text("value").Label("Value"),
			),
		)
}

func (p *Plugin) passing(r *web.Request) (widget.Stat, error) {
	results := p.run(r)
	ok, warn := 0, 0
	for _, res := range results {
		switch res.Status {
		case OK:
			ok++
		case Warn:
			warn++
		}
	}
	hint := lang.Get(r, "of :total", "total", len(results))
	if failed := len(results) - ok - warn; failed > 0 {
		hint += lang.Get(r, ", :count failing", "count", failed)
	}
	if warn > 0 {
		hint += lang.Get(r, ", :count with a warning", "count", warn)
	}
	return widget.Stat{Value: float64(ok), Hint: hint}, nil
}

func memory(r *web.Request) (widget.Stat, error) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return widget.Stat{Value: float64(m.HeapAlloc >> 20), Hint: lang.Get(r, "MB of heap; :total MB from the system", "total", m.Sys>>20)}, nil
}

// sinceFormat has no name of a month in it: it reads the same in any language.
const sinceFormat = "2006-01-02 15:04"

func uptime(r *web.Request) (widget.Stat, error) {
	d := time.Since(started)
	if d < time.Hour {
		return widget.Stat{Value: float64(int(d.Minutes())), Hint: lang.Get(r, "minutes, since :time", "time", started.Format(sinceFormat))}, nil
	}
	if d < 48*time.Hour {
		return widget.Stat{Value: float64(int(d.Hours())), Hint: lang.Get(r, "hours, since :time", "time", started.Format(sinceFormat))}, nil
	}
	return widget.Stat{Value: float64(int(d.Hours() / 24)), Hint: lang.Get(r, "days, since :time", "time", started.Format(sinceFormat))}, nil
}

func goroutines(r *web.Request) (widget.Stat, error) {
	return widget.Stat{Value: float64(runtime.NumGoroutine()), Hint: lang.Get(r, "running now")}, nil
}

func (p *Plugin) checkRows(r *web.Request) ([]map[string]any, error) {
	results := p.run(r)
	rows := make([]map[string]any, len(results))
	for i, res := range results {
		rows[i] = map[string]any{"check": lang.Get(r, res.Check), "status": string(res.Status), "detail": res.Detail, "ms": res.Took.Milliseconds()}
	}
	return rows, nil
}

func runtimeRows(r *web.Request) ([]map[string]any, error) {
	rows := []map[string]any{
		{"name": "Go", "value": runtime.Version()},
		{"name": lang.Get(r, "System"), "value": runtime.GOOS + "/" + runtime.GOARCH + ", " + lang.Choice(r, runtime.NumCPU(), "1 CPU", ":count CPUs")},
		{"name": lang.Get(r, "Started"), "value": started.Format(time.RFC3339)},
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return append(rows, map[string]any{"name": lang.Get(r, "Build"), "value": lang.Get(r, "no build information")}), nil
	}
	rows = append(rows, map[string]any{"name": lang.Get(r, "Module"), "value": info.Main.Path + " " + info.Main.Version})
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			rows = append(rows, map[string]any{"name": lang.Get(r, "Commit"), "value": s.Value})
		case "vcs.time":
			rows = append(rows, map[string]any{"name": lang.Get(r, "Committed"), "value": s.Value})
		case "vcs.modified":
			if s.Value == "true" {
				rows = append(rows, map[string]any{"name": lang.Get(r, "Built from"), "value": lang.Get(r, "uncommitted changes")})
			}
		}
	}
	for _, dep := range info.Deps {
		if dep.Path == "go.laravel.com" || dep.Path == "github.com/tungstengo/tungsten/admin" {
			rows = append(rows, map[string]any{"name": dep.Path, "value": dep.Version})
		}
	}
	return rows, nil
}
