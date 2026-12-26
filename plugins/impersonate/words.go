package impersonate

import (
	"embed"
	"io/fs"

	"github.com/tungstengo/tungsten/admin"
)

// words are the plugin's texts in the languages the panel speaks. A line of
// the app's own lang files wins over the one here.
//
//go:embed lang/*.json
var words embed.FS

func translate(r *admin.Registry) error {
	app := r.App()
	if app == nil {
		return nil
	}
	files, err := fs.Sub(words, "lang")
	if err != nil {
		return err
	}
	app.Translations(files)
	return nil
}
