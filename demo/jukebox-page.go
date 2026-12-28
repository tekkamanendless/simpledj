package demo

import (
	"log/slog"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

type JukeboxPage struct {
	app.Compo
}

func (c *JukeboxPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "JukeboxPage: OnMount")
}

func (c *JukeboxPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "JukeboxPage: OnNav")
}

func (c *JukeboxPage) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.H1().Text("Jukebox"),
		)
}
