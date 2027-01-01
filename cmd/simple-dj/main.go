package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexflint/go-arg"
	"github.com/emicklei/go-restful/v3"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	"github.com/rs/cors"
	"github.com/tekkamanendless/restfulwrapper"
	"github.com/tekkamanendless/simpledj"
	"github.com/tekkamanendless/simpledj/api"
	"github.com/tmaxmax/go-sse"
)

type Args struct {
	LogLevel       string `arg:"--log-level,-l,env:LOG_LEVEL" default:"info" description:"Log level."`
	Port           int    `arg:"--port,-p,env:PORT" default:"8080" description:"HTTP port to listen on."`
	MusicDirectory string `arg:"--music-dir,-m,env:MUSIC_DIR" default:"" description:"Directory to scan for music files."`
	StateFile      string `arg:"--state-file,-s,env:STATE_FILE" default:"jukebox.json" description:"File to store jukebox state."`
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

	library, err := simpledj.NewLibrary(simpledj.LibraryConfig{
		Directory:  args.MusicDirectory,
		Extensions: []string{".mp3", ".wav", ".ogg", ".flac"},
		Tags: []string{
			"American Rumba",
			"Bachata",
			"Bolero",
			"Cha Cha",
			"Foxtrot",
			"Fun",
			"Hustle",
			"International Rumba",
			"Jive",
			"Line Dance",
			"Mambo",
			"Merengue",
			"Meta",
			"Nightclub Two Step",
			"Paso Doble",
			"Polka",
			"Quickstep",
			"Rumba",
			"Salsa",
			"Samba",
			"Show Swing",
			"Show",
			"Swing",
			"Tango",
			"Texas Two Step",
			"Viennese Waltz",
			"Waltz",
			"West Coast Swing",
			"Zouk",
		},
	})
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create library.", "err", err)
		os.Exit(1)
	}

	sampleRate := beep.SampleRate(44100)
	speaker.Init(sampleRate, sampleRate.N(time.Second/30))

	jukeboxEvents := make(chan simpledj.Event)

	jukebox, err := simpledj.NewJukebox(simpledj.JukeboxConfig{
		SampleRate: sampleRate,
		EventCallback: func(event string, tags ...simpledj.EventTag) {
			go func() {
				slog.InfoContext(ctx, "Jukebox event.", "event", event, "tags", tags)
				jukeboxEvents <- simpledj.Event{
					Type: event,
					Tags: tags,
				}
			}()
		},
		Volume:    50,
		StateFile: args.StateFile,
	})
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create jukebox.", "err", err)
		os.Exit(1)
	}

	go func() {
		//time.Sleep(1 * time.Second) // DEBUG: wait a bit before starting so we can see the output.
		s := &sse.Server{}

		go func() {
			for jukeboxEvent := range jukeboxEvents {
				m := &sse.Message{}

				jsonContents, err := json.Marshal(jukeboxEvent)
				if err != nil {
					slog.ErrorContext(ctx, "Failed to marshal jukebox event.", "err", err)
					continue
				}
				m.AppendData(string(jsonContents))

				_ = s.Publish(m)
			}
		}()

		mux := http.NewServeMux()
		{
			webService := restfulwrapper.WebService("/api").
				Consumes(restful.MIME_JSON).
				Produces(restful.MIME_JSON)
			{
				session := webService.Session()
				session.Register(ctx, "/v1", &api.API{
					Jukebox: api.APIJukebox{
						Jukebox: jukebox,
					},
					Library: api.APILibrary{
						Library: library,
					},
				})
			}

			container := restful.NewContainer()
			container.Add(webService.WebService())
			container.Handle("/sse", s)

			mux.Handle("/", container)
		}
		mux.Handle("/sse", s)

		corsConfig := cors.New(cors.Options{
			AllowedOrigins:      []string{"*"},
			AllowedMethods:      []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
			AllowedHeaders:      []string{"Content-Type", "Accept", "Authorization", "Cache"},
			MaxAge:              3600,
			AllowCredentials:    true,
			AllowPrivateNetwork: true,
			Debug:               true,
		})

		err := http.ListenAndServe(fmt.Sprintf(":%d", args.Port), corsConfig.Handler(mux))
		if err != nil {
			slog.ErrorContext(ctx, "Failed to start web server.", "err", err)
			os.Exit(1)
		}
	}()

	{
		if jukebox.IsPaused() {
			slog.InfoContext(ctx, "Jukebox is paused.")
		} else {
			slog.InfoContext(ctx, "Jukebox is not paused.")
		}

		queue := jukebox.Queue()
		slog.InfoContext(ctx, "Jukebox queue.", "queue", len(queue))
		for _, entry := range queue {
			slog.InfoContext(ctx, "Entry.", "path", entry.Path, "title", entry.Title, "duration", entry.Duration, "tags", entry.Tags, "bpm", entry.BPM)
		}
	}

	{
		entries, err := library.GetEntries()
		if err != nil {
			slog.ErrorContext(ctx, "Failed to get library entries.", "err", err)
			os.Exit(1)
		}

		slog.InfoContext(ctx, "Library entries.", "entries", len(entries))
		/*
			for _, entry := range entries {
				slog.InfoContext(ctx, "Entry.", "path", entry.Path, "title", entry.Title, "duration", entry.Duration, "tags", entry.Tags, "bpm", entry.BPM)
			}
		*/
	}

	if false {
		results, err := library.Search(simpledj.SearchInput{
			Tags: []string{
				"West Coast Swing",
			},
			MinBPM:      50,
			MaxBPM:      79,
			MaxDuration: 3 * time.Minute,
			Query:       "",
		})
		if err != nil {
			slog.ErrorContext(ctx, "Failed to search library.", "err", err)
			os.Exit(1)
		}

		slog.InfoContext(ctx, "Search results.", "results", len(results))
		for _, result := range results {
			slog.InfoContext(ctx, "Result.", "path", result.Path, "title", result.Title, "duration", result.Duration, "tags", result.Tags, "bpm", result.BPM)

			err := jukebox.AddToQueue(result)
			if err != nil {
				slog.ErrorContext(ctx, "Failed to add to jukebox queue.", "err", err)
				os.Exit(1)
			}
		}
	}

	{
		queue := jukebox.Queue()
		slog.InfoContext(ctx, "Jukebox queue.", "queue", len(queue))
		for _, entry := range queue {
			slog.InfoContext(ctx, "Entry.", "path", entry.Path, "title", entry.Title, "duration", entry.Duration, "tags", entry.Tags, "bpm", entry.BPM)
		}
	}

	if false {
		err = jukebox.Play()
		if err != nil {
			slog.ErrorContext(ctx, "Failed to play jukebox.", "err", err)
			os.Exit(1)
		}

		slog.InfoContext(ctx, "Sleeping for 5 seconds.")
		time.Sleep(5 * time.Second)

		err = jukebox.Next()
		if err != nil {
			slog.ErrorContext(ctx, "Failed to next song.", "err", err)
			os.Exit(1)
		}

		slog.InfoContext(ctx, "Sleeping for 2 seconds.")
		time.Sleep(2 * time.Second)

		err = jukebox.Next()
		if err != nil {
			slog.ErrorContext(ctx, "Failed to next song.", "err", err)
			os.Exit(1)
		}

		slog.InfoContext(ctx, "Sleeping for 2 seconds.")
		time.Sleep(2 * time.Second)

		err = jukebox.Pause()
		if err != nil {
			slog.ErrorContext(ctx, "Failed to pause jukebox.", "err", err)
		}

		slog.InfoContext(ctx, "Sleeping for 5 seconds.")
		time.Sleep(5 * time.Second)

		position := jukebox.CurrentQueuePosition()
		slog.InfoContext(ctx, "Current queue position.", "position", position)

		err = jukebox.Play()
		if err != nil {
			slog.ErrorContext(ctx, "Failed to play jukebox.", "err", err)
			os.Exit(1)
		}

		err = jukebox.Skip(2*time.Minute + 22*time.Second)
		if err != nil {
			slog.ErrorContext(ctx, "Failed to skip song.", "err", err)
			os.Exit(1)
		}

		checkCount := 0
		for range time.NewTicker(1 * time.Second).C {
			checkCount++
			currentPosition := jukebox.CurrentQueuePosition()
			if checkCount%10 == 0 {
				slog.InfoContext(ctx, "Checking queue position.", "position", currentPosition)
			}
			if currentPosition != position {
				slog.InfoContext(ctx, "Queue position changed.", "position", currentPosition)
				break
			}
		}

		slog.InfoContext(ctx, "Our song is over.")

		err = jukebox.Pause()
		if err != nil {
			slog.ErrorContext(ctx, "Failed to pause jukebox.", "err", err)
		}

		{
			queue := jukebox.Queue()
			slog.InfoContext(ctx, "Jukebox queue.", "queue", len(queue))
			for _, entry := range queue {
				slog.InfoContext(ctx, "Entry.", "path", entry.Path, "title", entry.Title, "duration", entry.Duration, "tags", entry.Tags, "bpm", entry.BPM)
			}
		}

		slog.Info("Sleeping for 2 seconds.")
		time.Sleep(2 * time.Second)

		err = jukebox.Play()
		if err != nil {
			slog.ErrorContext(ctx, "Failed to play jukebox.", "err", err)
			os.Exit(1)
		}

		err = jukebox.RemoveFromQueue(jukebox.CurrentQueuePosition())
		if err != nil {
			slog.ErrorContext(ctx, "Failed to remove from jukebox queue.", "err", err)
			os.Exit(1)
		}

		slog.Info("Sleeping for 2 seconds.")
		time.Sleep(2 * time.Second)
	}

	select {} // Keep the main thread alive.

	slog.InfoContext(ctx, "Stopping jukebox.")
	err = jukebox.Stop()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to stop jukebox.", "err", err)
		os.Exit(1)
	}
}
