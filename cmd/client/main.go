package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/alexflint/go-arg"
	"github.com/gdamore/tcell/v2"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	"github.com/tekkamanendless/restapiclient"
	"github.com/tekkamanendless/simpledj"
	"github.com/tekkamanendless/simpledj/api"
	"github.com/tmaxmax/go-sse"
)

func drawTextLine(screen tcell.Screen, x, y int, s string, style tcell.Style) {
	for _, r := range s {
		screen.SetContent(x, y, r, nil, style)
		x++
	}
}

type audioPanel struct {
	jukeboxModel *JukeboxModel
	client       restapiclient.Client
}

func newAudioPanel(jukeboxModel *JukeboxModel, client restapiclient.Client) (*audioPanel, error) {
	if jukeboxModel == nil {
		return nil, errors.New("jukeboxModel is nil")
	}
	if client == nil {
		return nil, errors.New("client is nil")
	}
	return &audioPanel{
		jukeboxModel: jukeboxModel,
		client:       client,
	}, nil
}

func (ap *audioPanel) draw(screen tcell.Screen) {
	mainStyle := tcell.StyleDefault.
		Background(tcell.NewHexColor(0x473437)).
		Foreground(tcell.NewHexColor(0xD7D8A2))
	statusStyle := mainStyle.
		Foreground(tcell.NewHexColor(0xDDC074)).
		Bold(true)

	screen.Fill(' ', mainStyle)

	drawTextLine(screen, 0, 0, "Welcome to the Simple DJ client.", mainStyle)
	drawTextLine(screen, 0, 1, "Press [ESC] to quit.", mainStyle)
	drawTextLine(screen, 0, 2, "Press [SPACE] to pause/resume.", mainStyle)

	position := ap.jukeboxModel.CurrentPosition.Round(time.Second)
	length := ap.jukeboxModel.CurrentLength.Round(time.Second)
	volume := ap.jukeboxModel.Volume
	speed := ap.jukeboxModel.Speed

	drawTextLine(screen, 0, 4, "Song: "+ap.jukeboxModel.CurrentSongTitle, mainStyle)

	positionStatus := fmt.Sprintf("%v / %v", position.Round(time.Second), length.Round(time.Second))
	volumeStatus := fmt.Sprintf("%.1f", volume)
	speedStatus := fmt.Sprintf("%.3fx", speed)

	drawTextLine(screen, 0, 5, "Position (Q/W):", mainStyle)
	drawTextLine(screen, 16, 5, positionStatus, statusStyle)

	drawTextLine(screen, 0, 6, "Volume   (A/S):", mainStyle)
	drawTextLine(screen, 16, 6, volumeStatus, statusStyle)

	drawTextLine(screen, 0, 7, "Speed    (Z/X):", mainStyle)
	drawTextLine(screen, 16, 7, speedStatus, statusStyle)

	queuePosition := ap.jukeboxModel.CurrentQueuePosition
	if queuePosition >= 0 {
		queuePosition++
	}
	queueLength := ap.jukeboxModel.QueueLength
	drawTextLine(screen, 0, 8, "Queue: "+fmt.Sprintf("%v / %v", queuePosition, queueLength), mainStyle)
}

func (ap *audioPanel) handle(event tcell.Event) (changed, quit bool) {
	ctx := context.Background()

	switch event := event.(type) {
	case *tcell.EventKey:
		switch event.Key() {
		case tcell.KeyESC:
			return false, true
		case tcell.KeyLeft:
			ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/seek?duration=-10s", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			return false, false
		case tcell.KeyRight:
			ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/seek?duration=10s", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			return false, false
		case tcell.KeyUp:
			ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/previous", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			return false, false
		case tcell.KeyDown:
			ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/next", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			return false, false
		}

		if event.Key() != tcell.KeyRune {
			return false, false
		}

		switch unicode.ToLower(event.Rune()) {
		case ' ':
			if ap.jukeboxModel.IsPlaying {
				ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/pause", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			} else {
				ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/play", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			}
			return false, false

		case 'q', 'w':
			if event.Rune() == 'q' {
				ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/seek?duration=-10s", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			}
			if event.Rune() == 'w' {
				ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/seek?duration=10s", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			}
			return false, false

		case 'a':
			ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/volume", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			return false, false

		case 's':
			ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/volume", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			return false, false

		case 'z':
			ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/speed", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			return false, false

		case 'x':
			ap.client.Do(ctx, http.MethodPost, "/api/v1/jukebox/speed", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
			return false, false
		}
	}
	return false, false
}

type JukeboxModel struct {
	IsPlaying            bool
	CurrentQueuePosition int
	QueueLength          int
	CurrentSongTitle     string
	CurrentPosition      time.Duration
	CurrentLength        time.Duration
	Volume               float64
	Speed                float64
}

type Args struct {
	LogLevel string `arg:"--log-level,-l,env:LOG_LEVEL" default:"info" description:"Log level."`
	Port     int    `arg:"--port,-p,env:PORT" default:"8080" description:"HTTP port to listen on."`
}

func main() {
	ctx := context.Background()

	args := Args{}
	arg.MustParse(&args)

	slogConfig := slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if a.Key == slog.SourceKey {
				source, _ := a.Value.Any().(*slog.Source)
				if source != nil {
					source.File = filepath.Base(source.File)
				}
			}
			return a
		},
	}
	switch strings.ToLower(args.LogLevel) {
	case "debug":
		slogConfig.Level = slog.LevelDebug
	case "info":
		slogConfig.Level = slog.LevelInfo
	case "warn":
		slogConfig.Level = slog.LevelWarn
	case "error":
		slogConfig.Level = slog.LevelError
	}
	var handler slog.Handler
	w := os.Stderr
	handler =
		tint.NewHandler(w, &tint.Options{
			NoColor:     !isatty.IsTerminal(w.Fd()),
			AddSource:   slogConfig.AddSource,
			Level:       slogConfig.Level,
			ReplaceAttr: slogConfig.ReplaceAttr,
		})
	slog.SetDefault(slog.New(slog.NewMultiHandler(
		handler,
	)))

	jukeboxModel := JukeboxModel{}
	restClient := restapiclient.New(restapiclient.OptionBaseURL(fmt.Sprintf("http://localhost:%d", args.Port)))

	{
		var status api.StatusOutput
		err := restClient.Do(ctx, http.MethodGet, "/api/v1/jukebox/status", nil, &status)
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
	}

	modelUpdateChannel := make(chan struct{})
	go func() {
		sseClient := sse.Client{
			HTTPClient: &http.Client{},
			Backoff: sse.Backoff{
				InitialInterval: 1 * time.Second,
				MaxInterval:     2 * time.Second,
				//MaxElapsedTime:  30 * time.Second,
			},
		}

		r, err := http.NewRequest(http.MethodGet, fmt.Sprintf("http://localhost:%d/sse", args.Port), http.NoBody)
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
						jukeboxModel.CurrentQueuePosition = int(tag.Value.(float64))
					case "length":
						jukeboxModel.QueueLength = int(tag.Value.(float64))
					}
				}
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
				{
					var status api.StatusOutput
					err := restClient.Do(ctx, http.MethodGet, "/api/v1/jukebox/status", nil, &status)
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
				}
			}
			eventCount++

			modelUpdateChannel <- struct{}{}
		})

		if err := conn.Connect(); err != nil {
			slog.ErrorContext(ctx, "Failed to connect to SSE server.", "err", err)
			os.Exit(1)
		}
	}()

	screen, err := tcell.NewScreen()
	if err != nil {
		report(err)
	}
	err = screen.Init()
	if err != nil {
		report(err)
	}
	defer screen.Fini()

	ap, err := newAudioPanel(&jukeboxModel, restClient)
	if err != nil {
		report(err)
	}

	screen.Clear()
	ap.draw(screen)
	screen.Show()

	seconds := time.Tick(time.Second)
	events := make(chan tcell.Event)
	go func() {
		for {
			events <- screen.PollEvent()
		}
	}()

loop:
	for {
		select {
		case event := <-events:
			changed, quit := ap.handle(event)
			if quit {
				break loop
			}
			if changed {
				screen.Clear()
				ap.draw(screen)
				screen.Show()
			}
		case <-seconds:
			screen.Clear()
			ap.draw(screen)
			screen.Show()
		case <-modelUpdateChannel:
			screen.Clear()
			ap.draw(screen)
			screen.Show()
		}
	}
}

func report(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
