package demo

import (
	"log/slog"
	"strconv"
	"strings"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
	"github.com/tekkamanendless/simpledj"
)

type LibraryPage struct {
	app.Compo

	libraryEntries []simpledj.LibraryEntry
}

func (c *LibraryPage) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "LibraryPage: OnMount")

	songs, err := globalClient.Library().GetSongs(ctx.Context)
	if err != nil {
		slog.ErrorContext(ctx.Context, "Failed to get library songs.", "err", err)
	} else {
		c.libraryEntries = songs
	}
}

func (c *LibraryPage) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "LibraryPage: OnNav")
}

func (c *LibraryPage) Render() app.UI {
	return blazar.Page().
		Body(
			blazar.Snackbar().
				Observe("snackbar-message"),
			app.H1().Text("Library"),
			blazar.Table[simpledj.LibraryEntry]().
				Columns(
					[]blazar.TableColumn[simpledj.LibraryEntry]{
						{
							Name:        "Title",
							DisplayName: "Title",
							Value: func(item simpledj.LibraryEntry) any {
								return item.Title
							},
						},
						{
							Name:        "Duration",
							DisplayName: "Duration",
							Value: func(item simpledj.LibraryEntry) any {
								return item.Duration.String()
							},
						},
						{
							Name:        "BPM",
							DisplayName: "BPM",
							Value: func(item simpledj.LibraryEntry) any {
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
							Value: func(item simpledj.LibraryEntry) any {
								return strings.Join(item.Tags, ", ")
							},
						},
					},
				).
				RowIDFunction(func(item simpledj.LibraryEntry) string {
					return item.Path
				}).
				Rows(c.libraryEntries).
				RowAction(
					blazar.RowAction[simpledj.LibraryEntry]{
						Icon: tabler.IconOutlinePlaylistAdd,
						Function: func(ctx app.Context, item simpledj.LibraryEntry) {
							globalClient.Jukebox().AddToQueue(ctx, []simpledj.LibraryEntry{item})
						},
					},
					blazar.RowAction[simpledj.LibraryEntry]{
						Icon: tabler.IconOutlinePlayerSkipForward,
						Function: func(ctx app.Context, item simpledj.LibraryEntry) {
							globalClient.Jukebox().AddToQueueNext(ctx, []simpledj.LibraryEntry{item})
						},
					},
					blazar.RowAction[simpledj.LibraryEntry]{
						Icon: tabler.IconOutlinePlayerPlay,
						Function: func(ctx app.Context, item simpledj.LibraryEntry) {
							globalClient.Jukebox().AddToQueueNext(ctx, []simpledj.LibraryEntry{item})
							globalClient.Jukebox().Next(ctx)
						},
					},
				).
				PageSize(50),
		)
}
