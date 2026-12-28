package main

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexflint/go-arg"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	simpledj "github.com/tekkamanendless/simple-dj"
)

type Args struct {
	LogLevel       string `arg:"--log-level,-l,env:LOG_LEVEL" default:"info" description:"Log level."`
	Port           int    `arg:"--port,-p,env:PORT" default:"8080" description:"HTTP port to listen on."`
	MusicDirectory string `arg:"--music-dir,-m,env:MUSIC_DIR" default:"" description:"Directory to scan for music files."`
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

	speaker.Init(beep.SampleRate(44100), beep.SampleRate(44100).N(time.Second/30))

	jukebox, err := simpledj.NewJukebox(simpledj.JukeboxConfig{
		Volume: 50,
	})
	if err != nil {
		slog.ErrorContext(ctx, "Failed to create jukebox.", "err", err)
		os.Exit(1)
	}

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

	{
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

	err = jukebox.Play()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to play jukebox.", "err", err)
		os.Exit(1)
	}

	slog.InfoContext(ctx, "Sleeping for 10 seconds.")
	time.Sleep(10 * time.Second)

	err = jukebox.Next()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to next song.", "err", err)
		os.Exit(1)
	}

	slog.InfoContext(ctx, "Sleeping for 5 seconds.")
	time.Sleep(10 * time.Second)

	err = jukebox.Next()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to next song.", "err", err)
		os.Exit(1)
	}

	slog.InfoContext(ctx, "Sleeping for 5 seconds.")
	time.Sleep(10 * time.Second)

	err = jukebox.Pause()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to pause jukebox.", "err", err)
	}

	slog.InfoContext(ctx, "Sleeping for 10 seconds.")
	time.Sleep(10 * time.Second)

	position := jukebox.CurrentQueuePosition()
	slog.InfoContext(ctx, "Current queue position.", "position", position)

	err = jukebox.Play()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to play jukebox.", "err", err)
		os.Exit(1)
	}

	for range time.NewTicker(1 * time.Second).C {
		currentPosition := jukebox.CurrentQueuePosition()
		if currentPosition != position {
			break
		}
	}

	slog.InfoContext(ctx, "Sleeping for 10 seconds.")
	time.Sleep(10 * time.Second)

	err = jukebox.Stop()
	if err != nil {
		slog.ErrorContext(ctx, "Failed to stop jukebox.", "err", err)
		os.Exit(1)
	}
}
