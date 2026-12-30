package demo

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/blazar/htmlelement"
	"github.com/go-app-blazar/blazar/htmlevent"
	"github.com/go-app-blazar/router"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
	"github.com/tekkamanendless/restapiclient"
	"github.com/tekkamanendless/simpledj"
	"github.com/tekkamanendless/simpledj/api"
	"github.com/tmaxmax/go-sse"
)

type Layout struct {
	app.Compo
	router.LayoutComponent
}

var _ router.Layout = (*Layout)(nil)
var _ app.Mounter = (*Layout)(nil)

func (c *Layout) refreshModel(ctx context.Context) {
	{
		var status api.StatusOutput
		err := globalRestClient.Do(ctx, http.MethodGet, "/api/v1/jukebox/status", nil, &status)
		if err != nil {
			slog.ErrorContext(ctx, "Failed to get jukebox status.", "err", err)
		} else {
			jukeboxModel.IsPlaying = status.IsPlaying
			jukeboxModel.CurrentQueuePosition = status.CurrentQueuePosition
			jukeboxModel.QueueLength = status.QueueLength
			jukeboxModel.CurrentSongTitle = status.CurrentSongTitle
			jukeboxModel.CurrentPosition = status.CurrentPosition
			jukeboxModel.CurrentLength = status.CurrentLength
			jukeboxModel.Volume = status.Volume
			jukeboxModel.Speed = status.Speed
		}

		var queueOutput api.QueueOutput
		err = globalRestClient.Do(ctx, http.MethodGet, "/api/v1/jukebox/queue", nil, &queueOutput)
		if err != nil {
			slog.ErrorContext(ctx, "Failed to get jukebox queue.", "err", err)
		} else {
			jukeboxModel.Queue = queueOutput.Queue
		}
		jukeboxModel.Queue = queueOutput.Queue
	}
}

func (c *Layout) OnMount(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Layout: OnMount")

	globalRestClient = restapiclient.New(restapiclient.OptionBaseURL(app.Getenv("SERVER_URL")))

	ctx.Handle("jukebox-model-updated", func(ctx app.Context, a app.Action) {
		slog.InfoContext(ctx.Context, "Layout: jukebox-model-updated")
		ctx.Update()
	})

	ctx.Async(func() {
		c.refreshModel(ctx)
		ctx.NewAction("jukebox-model-updated")

		go func() {
			sseClient := sse.Client{
				HTTPClient: &http.Client{},
				Backoff: sse.Backoff{
					InitialInterval: 1 * time.Second,
					MaxInterval:     2 * time.Second,
					//MaxElapsedTime:  30 * time.Second,
				},
			}

			r, err := http.NewRequest(http.MethodGet, app.Getenv("SERVER_URL")+"/sse", http.NoBody)
			if err != nil {
				slog.ErrorContext(ctx, "Failed to create HTTP request.", "err", err)
				os.Exit(1)
			}
			conn := sseClient.NewConnection(r)

			eventCount := 0
			conn.SubscribeMessages(func(ev sse.Event) {
				var jukeboxEvent simpledj.Event
				err := json.Unmarshal([]byte(ev.Data), &jukeboxEvent)
				if err != nil {
					slog.ErrorContext(ctx, "Failed to unmarshal Jukebox event.", "err", err)
					return
				}

				switch jukeboxEvent.Type {
				case simpledj.EventQueueChanged:
					for _, tag := range jukeboxEvent.Tags {
						switch tag.Name {
						case "position":
							originalQueuePosition := jukeboxModel.CurrentQueuePosition
							jukeboxModel.CurrentQueuePosition = int(tag.Value.(float64))

							if originalQueuePosition != jukeboxModel.CurrentQueuePosition {
								if originalQueuePosition >= 0 {
									jukeboxModel.Queue[originalQueuePosition].IsPlaying = false
								}
								if jukeboxModel.CurrentQueuePosition >= 0 {
									jukeboxModel.Queue[jukeboxModel.CurrentQueuePosition].IsPlaying = true
								}
							}
						case "length":
							jukeboxModel.QueueLength = int(tag.Value.(float64))
						}
					}

					var queueOutput api.QueueOutput
					err := globalRestClient.Do(ctx, http.MethodGet, "/api/v1/jukebox/queue", nil, &queueOutput)
					if err != nil {
						slog.ErrorContext(ctx, "Failed to get jukebox queue.", "err", err)
					} else {
						jukeboxModel.Queue = queueOutput.Queue
					}
					jukeboxModel.Queue = queueOutput.Queue
				case simpledj.EventSongChanged:
					for _, tag := range jukeboxEvent.Tags {
						switch tag.Name {
						case "position":
							jukeboxModel.CurrentQueuePosition = int(tag.Value.(float64))
						case "title":
							jukeboxModel.CurrentSongTitle = tag.Value.(string)
						}
					}
				case simpledj.EventPlayingChanged:
					for _, tag := range jukeboxEvent.Tags {
						switch tag.Name {
						case "playing":
							jukeboxModel.IsPlaying = tag.Value.(bool)
						}
					}
				case simpledj.EventPositionChanged:
					for _, tag := range jukeboxEvent.Tags {
						switch tag.Name {
						case "position":
							jukeboxModel.CurrentPosition = time.Duration(tag.Value.(float64))
						case "length":
							jukeboxModel.CurrentLength = time.Duration(tag.Value.(float64))
						}
					}
				}

				if eventCount%200 == 0 {
					c.refreshModel(ctx)
				}
				eventCount++

				ctx.NewAction("jukebox-model-updated")
			})

			if err := conn.Connect(); err != nil {
				slog.ErrorContext(ctx, "Failed to connect to SSE server.", "err", err)
				os.Exit(1)
			}
		}()
	})
}

func (c *Layout) OnNav(ctx app.Context) {
	slog.InfoContext(ctx.Context, "Layout: OnNav", "url", ctx.Page().URL())
}

func (c *Layout) Render() app.UI {
	slog.InfoContext(context.TODO(), "Layout: Render")

	mainLayout := blazar.MainLayout().
		HeadlineBody(
			app.A().Href("/").Text("Simple DJ"),
		).
		TrailerBody(
			blazar.Button().
				Round(true).
				Icon(tabler.IconOutlineRefresh).
				OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
					c.refreshModel(ctx)
					ctx.NewAction("jukebox-model-updated")
				}),
		).
		SubtitleBody(
			app.Div().
				Style("font-size", "0.8em").
				Text("A project by Take The Lead Dance Studio"),
			app.Div().
				Class("jukebox-panel").
				Body(
					app.Div().
						Class("jukebox-title").
						Text(jukeboxModel.CurrentSongTitle),
					app.Div().
						Class("jukebox-controls").
						Body(
							blazar.Button().
								Style("font-size", "1em").
								Icon(tabler.IconOutlinePlayerSkipBack).
								Round(true).
								Disabled(jukeboxModel.QueueLength == 0 || jukeboxModel.CurrentQueuePosition == 0).
								OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
									globalRestClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/previous", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
								}),
							blazar.Button().
								Style("font-size", "1.5em").
								Icon(tabler.IconOutlinePlayerTrackPrev).
								Round(true).
								OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
									globalRestClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/skip?duration=-10s", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
								}),
							blazar.Button().
								Style("font-size", "2em").
								Icon(func() string {
									if jukeboxModel.IsPlaying {
										return tabler.IconOutlinePlayerPause
									}
									return tabler.IconOutlinePlayerPlay
								}()).
								Round(true).
								OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
									if jukeboxModel.IsPlaying {
										globalRestClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/pause", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
									} else {
										globalRestClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/play", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
									}
								}),
							blazar.Button().
								Style("font-size", "1.5em").
								Icon(tabler.IconOutlinePlayerTrackNext).
								Round(true).
								OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
									globalRestClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/skip?duration=10s", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
								}),
							blazar.Button().
								Style("font-size", "1em").
								Icon(tabler.IconOutlinePlayerSkipForward).
								Round(true).
								Disabled(jukeboxModel.QueueLength == 0 || jukeboxModel.CurrentQueuePosition == jukeboxModel.QueueLength-1).
								OnClick(func(ctx app.Context, e htmlevent.MouseEvent) {
									globalRestClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/next", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
								}),
						),
					app.Div().
						Class("jukebox-progress-bar").
						Body(
							app.Span().
								Class("jukebox-progress-bar__duration").
								Style("text-align", "right").
								Text(jukeboxModel.CurrentPosition.String()),
							blazar.Input[int]().
								Type("range").
								Min(0).
								Max(int(jukeboxModel.CurrentLength.Seconds())).
								Outline(false).
								Value(int(jukeboxModel.CurrentPosition.Seconds())).
								OnChange(func(ctx app.Context, e htmlevent.Event) {
									slog.Info("Progress bar changed", "value", e.Target.(htmlelement.HTMLElement).JSValue().Get("value"))
									intValue, err := strconv.Atoi(e.Target.(htmlelement.HTMLElement).JSValue().Get("value").String())
									if err != nil {
										slog.Error("Failed to convert value to int", "err", err)
										return
									}
									newPosition := time.Duration(intValue) * time.Second
									slog.Info("Progress bar changed", "newPosition", newPosition)
									globalRestClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/seek?position="+newPosition.String(), nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
								}),
							app.Span().
								Class("jukebox-progress-bar__duration").
								Style("text-align", "left").
								Text((jukeboxModel.CurrentPosition-jukeboxModel.CurrentLength).String()),
						),
					app.Div().
						Class("jukebox-queue-progress-bar").
						Body(
							app.Span().
								Text(func() string {
									if jukeboxModel.CurrentQueuePosition < 0 {
										return fmt.Sprintf("%d songs", jukeboxModel.QueueLength)
									}
									return fmt.Sprintf("%d / %d songs", jukeboxModel.CurrentQueuePosition+1, jukeboxModel.QueueLength)
								}()),
						),
				),
		).
		Fullscreen(true).
		DrawerBody(
			blazar.Menu().
				Auto(
					blazar.Automenu(),
				),
		).
		Body(c.LayoutView())

	return mainLayout
}
