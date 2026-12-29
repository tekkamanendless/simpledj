package demo

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
	"github.com/tekkamanendless/simpledj"
)

type JukeboxPage struct {
	app.Compo

	currentQueuePosition int
	queue                []simpledj.JukeboxEntry
}

func (c *JukeboxPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "JukeboxPage: OnMount")

	ctx.Handle("jukebox-model-updated", func(ctx app.Context, a app.Action) {
		slog.InfoContext(ctx.Context, "JukeboxPage: jukebox-model-updated")

		c.currentQueuePosition = jukeboxModel.CurrentQueuePosition
		c.queue = jukeboxModel.Queue

		ctx.Update()
	})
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
			blazar.Table[simpledj.JukeboxEntry]().
				Columns(
					[]blazar.TableColumn[simpledj.JukeboxEntry]{
						{
							Name:        "Title",
							DisplayName: "Title",
							Value: func(item simpledj.JukeboxEntry) any {
								if item.IsPlaying {
									return app.B().Text(item.Title)
								}
								return item.Title
							},
						},
						{
							Name:        "Duration",
							DisplayName: "Duration",
							Value: func(item simpledj.JukeboxEntry) any {
								return item.Duration.String()
							},
						},
						{
							Name:        "BPM",
							DisplayName: "BPM",
							Value: func(item simpledj.JukeboxEntry) any {
								values := make([]string, len(item.BPM))
								for i, value := range item.BPM {
									values[i] = strconv.Itoa(int(value))
								}
								return strings.Join(values, ", ")
							},
						},
						{
							Name:        "Tags",
							DisplayName: "Tags",
							Value: func(item simpledj.JukeboxEntry) any {
								return strings.Join(item.Tags, ", ")
							},
						},
					},
				).
				RowIDFunction(func(item simpledj.JukeboxEntry) string {
					return item.Path
				}).
				Rows(c.queue),
		)
}
