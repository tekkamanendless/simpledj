package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/alexflint/go-arg"
	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	"github.com/tmaxmax/go-sse"
)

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

	client := sse.Client{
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
	conn := client.NewConnection(r)

	conn.SubscribeMessages(func(ev sse.Event) {
		slog.InfoContext(ctx, "Jukebox event.", "event", ev.Data)
	})

	if err := conn.Connect(); err != nil {
		slog.ErrorContext(ctx, "Failed to connect to SSE server.", "err", err)
		os.Exit(1)
	}
}
