package feature_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/lang"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"github.com/tungstengo/tungsten/admin"
	"github.com/tungstengo/tungsten/admin/action"
	"github.com/tungstengo/tungsten/admin/column"
	"github.com/tungstengo/tungsten/plugins/backup"
	"github.com/tungstengo/tungsten/plugins/calendar"
	"github.com/tungstengo/tungsten/plugins/health"
	"github.com/tungstengo/tungsten/plugins/impersonate"
	"github.com/tungstengo/tungsten/plugins/logs"
	"github.com/tungstengo/tungsten/plugins/mcp"
	queuepanel "github.com/tungstengo/tungsten/plugins/queue"

	"app/database/migrations"
	"app/models"
)

// The demo has every official plugin, so what they say is tested here.

const pluginsDir = "../../../plugins"

// pluginLocales are the languages the panel speaks, as the files are named.
var pluginLocales = []string{"en", "ar", "de", "es", "fr", "pt", "tr"}

// notToPeople are answers a program gets, in English like any API's.
var notToPeople = []string{
	"Your account may not connect an assistant.",
	"This key was made in another workspace. Make a new one.",
}

type people struct {
	admin.Base[models.User]
	actions []action.Action
}

func (people) Meta() admin.Meta { return admin.Meta{Slug: "people", Label: "xx people"} }

func (people) Table() []column.Column { return []column.Column{column.Text("email").Label("xx email")} }

func (p people) Actions() []action.Action { return p.actions }

func pluginApp(t *testing.T, base string, plugins ...admin.Plugin) *laraveltest.Client {
	t.Helper()
	shown := people{}
	if len(plugins) > 0 {
		shown.actions = []action.Action{impersonate.New[models.User]().Action()}
	}
	return laraveltest.New(t, laravel.Options{
		Drivers: []db.Driver{sqlite.Driver}, Migrations: migrations.All,
		Packages: []laravel.Package{admin.New(func(c *admin.Config) {
			c.CanAccess = func(*web.Request) error { return nil }
			c.Resources = []admin.Resource{shown}
			c.Plugins = plugins
		})},
	}, laraveltest.Env(map[string]string{"APP_BASE_PATH": base, "DATABASE_URL": "sqlite://:memory:"}), laraveltest.RefreshDatabase)
}

// labelsOf are the labels admin:lang lists for a language nobody brings.
func labelsOf(t *testing.T, plugins ...admin.Plugin) map[string]bool {
	t.Helper()
	base := t.TempDir()
	pluginApp(t, base, plugins...).Command("admin:lang nl").AssertSuccessful()
	data, err := os.ReadFile(filepath.Join(base, "lang", "nl.json"))
	if err != nil {
		t.Fatal(err)
	}
	var lines map[string]string
	if err := json.Unmarshal(data, &lines); err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for text := range lines {
		out[text] = true
	}
	return out
}

func text(e ast.Expr) (string, bool) {
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	s, err := strconv.Unquote(lit.Value)
	return s, err == nil
}

// toldBy are the sentences a plugin's code puts into the user's language.
func toldBy(t *testing.T, name string) map[string]bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(pluginsDir, name, "*.go"))
	if err != nil || len(files) == 0 {
		t.Fatalf("%s: no source: %v", name, err)
	}
	told, consts, asked := map[string]bool{}, map[string]string{}, map[string]string{}
	set := token.NewFileSet()
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(set, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		inEnglish := func(e ast.Expr) {
			if s, ok := text(e); ok && !slices.Contains(notToPeople, s) {
				t.Errorf("%s: %q goes to the user in English: put it through lang.Get", set.Position(e.Pos()), s)
			}
		}
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.ValueSpec:
				for i, v := range n.Values {
					if s, ok := text(v); ok {
						consts[n.Names[i].Name] = s
					}
					// The health plugin's checks, each named first.
					if list, ok := v.(*ast.CompositeLit); ok && n.Names[i].Name == "checks" {
						for _, c := range list.Elts {
							if s, ok := text(c.(*ast.CompositeLit).Elts[0]); ok {
								told[s] = true
							}
						}
					}
				}
			case *ast.KeyValueExpr:
				if key, ok := n.Key.(*ast.Ident); ok && (key.Name == "Hint" || key.Name == "Note") {
					inEnglish(n.Value)
				}
			case *ast.CallExpr:
				if f, ok := n.Fun.(*ast.Ident); ok && f.Name == "sizeStat" {
					s, _ := text(n.Args[1])
					told[s] = true
				}
				f, ok := n.Fun.(*ast.SelectorExpr)
				if !ok {
					return true
				}
				from, _ := f.X.(*ast.Ident)
				switch {
				case from != nil && from.Name == "lang" && (f.Sel.Name == "Get" || f.Sel.Name == "Choice"):
					at := 1
					if f.Sel.Name == "Choice" {
						at = 3
					}
					if s, ok := text(n.Args[at]); ok {
						told[s] = true
					} else if id, ok := n.Args[at].(*ast.Ident); ok {
						asked[id.Name] = set.Position(n.Pos()).String()
					}
				case from != nil && (from.Name == "auth" && f.Sel.Name == "Deny" || from.Name == "action" && f.Sel.Name == "Message"):
					inEnglish(n.Args[0])
				}
			}
			return true
		})
	}
	for id, at := range asked {
		if s, ok := consts[id]; ok {
			told[s] = true
		} else if id != "hint" { // sizeStat's, which are above
			t.Errorf("%s: lang.Get takes the sentence itself or a constant, for this test to find", at)
		}
	}
	return told
}

// Whatever an official plugin says, its labels too, it says in every language
// the panel speaks, without the app translating it.
func TestThePluginsSpeakThePanelsLanguages(t *testing.T) {
	own := labelsOf(t)
	all := map[string]map[string]string{} // text → locale → translation
	from := map[string]string{}
	plugins := map[string]admin.Plugin{
		"backup": backup.New(), "calendar": calendar.New().Show("people", "email"), "health": health.New(),
		"impersonate": impersonate.New[models.User](), "logs": logs.New(),
		"mcp": mcp.New[models.User]().Resources("people"), "queue": queuepanel.New(),
	}
	if dirs, err := os.ReadDir(pluginsDir); err != nil || len(dirs) != len(plugins) {
		t.Fatalf("the test knows %d plugins, the folder has %d (%v)", len(plugins), len(dirs), err)
	}
	filled := regexp.MustCompile(`:[a-z]+`)
	values := func(s string) []string { return slices.Sorted(slices.Values(filled.FindAllString(s, -1))) }
	for _, name := range slices.Sorted(maps.Keys(plugins)) {
		says := toldBy(t, name)
		for label := range labelsOf(t, plugins[name]) {
			if !own[label] {
				says[label] = true
			}
		}
		if name != "impersonate" { // the test's own resource shows its button for all
			delete(says, "Sign in as")
			delete(says, "Sign in as this user? You will see the app as they do, until you go back to your own account.")
		}
		for _, locale := range pluginLocales {
			file := filepath.Join(pluginsDir, name, "lang", locale+".json")
			data, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var lines map[string]any
			if err := json.Unmarshal(data, &lines); err != nil {
				t.Fatalf("%s: %v", file, err)
			}
			for text := range says {
				forms, plural := lines[text].(map[string]any)
				if !plural {
					forms = map[string]any{"other": lines[text]}
				}
				said, _ := forms["other"].(string)
				if said == "" {
					t.Errorf("%s has no %q", file, text)
					continue
				}
				if locale == "en" && said != text {
					t.Errorf("%s says %q for %q", file, said, text)
				}
				for form, line := range forms {
					want, has := values(text), values(line.(string))
					if form != "other" && !slices.Contains(has, ":count") { // "one job"
						want = slices.DeleteFunc(want, func(v string) bool { return v == ":count" })
					}
					if !slices.Equal(want, has) {
						t.Errorf("%s: %q fills in %v, not %v", file, line, has, want)
					}
				}
				if all[text] == nil {
					all[text], from[text] = map[string]string{}, name
				}
				if other, there := all[text][locale]; there && other != said {
					t.Errorf("%s says %q for %q, the %s plugin %q: only one of them is ever shown", file, said, text, from[text], other)
				}
				all[text][locale] = said
			}
			for text := range lines {
				if !says[text] {
					t.Errorf("%s translates %q, which the plugin does not say", file, text)
				}
			}
		}
	}

	// The files reach the app that has the plugins.
	ctx := pluginApp(t, t.TempDir(), slices.Collect(maps.Values(plugins))...).Context()
	for text, said := range all {
		for locale, want := range said {
			if got := lang.Get(lang.WithLocale(ctx, locale), text); got != want {
				t.Errorf("in %s %q is %q, want %q", locale, text, got, want)
			}
		}
	}
	if len(all) < 150 {
		t.Errorf("only %d texts were found: the test reads less than the plugins say", len(all))
	}
}
