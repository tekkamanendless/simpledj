package simpledj

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"
)

type jukeboxImplementation struct {
	controller           beep.Ctrl
	currentStream        beep.StreamSeeker
	currentContext       context.Context
	currentContextCancel context.CancelFunc

	queue                []LibraryEntry
	currentQueuePosition int
	volume               int
}

var _ Jukebox = (*jukeboxImplementation)(nil)

type JukeboxConfig struct {
	Volume int
}

func NewJukebox(config JukeboxConfig) (Jukebox, error) {
	return &jukeboxImplementation{
		controller: beep.Ctrl{
			Paused: true,
		},
		volume: config.Volume,
	}, nil
}

func (j *jukeboxImplementation) CurrentQueuePosition() (int, error) {
	return j.currentQueuePosition, nil
}

func (j *jukeboxImplementation) Queue() ([]LibraryEntry, error) {
	return j.queue, nil
}

func (j *jukeboxImplementation) AddToQueue(entries ...LibraryEntry) error {
	j.queue = append(j.queue, entries...)
	return nil
}

func (j *jukeboxImplementation) RemoveFromQueue(index int) error {
	if index < 0 || index >= len(j.queue) {
		return errors.New("index out of range")
	}
	if index < j.currentQueuePosition {
		j.currentQueuePosition--
	}
	j.queue = slices.Delete(j.queue, index, 1)
	return nil
}

func (j *jukeboxImplementation) ClearQueue() error {
	j.queue = []LibraryEntry{}
	j.currentQueuePosition = 0
	return nil
}

func (j *jukeboxImplementation) Next() error {
	if j.currentQueuePosition >= len(j.queue)-1 {
		return errors.New("no next song")
	}
	j.currentQueuePosition++
	slog.Info("jukeboxImplementation: next song selected.", "currentQueuePosition", j.currentQueuePosition)
	j.loadSong(j.queue[j.currentQueuePosition])
	return nil
}

func (j *jukeboxImplementation) Previous() error {
	if j.currentQueuePosition <= 0 {
		return errors.New("no previous song")
	}
	j.currentQueuePosition--
	slog.Info("jukeboxImplementation: previous song selected.", "currentQueuePosition", j.currentQueuePosition)
	j.loadSong(j.queue[j.currentQueuePosition])
	return nil
}

func (j *jukeboxImplementation) loadSong(song LibraryEntry) error {
	slog.Info("jukeboxImplementation: loading song.", "song", song)
	return nil
}

func (j *jukeboxImplementation) Volume() int {
	return j.volume
}

func (j *jukeboxImplementation) SetVolume(volume int) error {
	j.volume = volume
	return nil
}

func (j *jukeboxImplementation) IsPaused() bool {
	return j.controller.Paused
}

func (j *jukeboxImplementation) Play() error {
	if !j.controller.Paused {
		return errors.New("jukebox is already running")
	}
	slog.Info("jukeboxImplementation: Play called.")

	speaker.Lock()
	j.controller.Paused = false
	playOnSpeaker := false
	if j.controller.Streamer == nil {
		slog.Info("jukeboxImplementation: Streamer is nil.  Creating a new one.")
		j.controller.Streamer = j
		ctx, ctxCancel := context.WithCancel(context.Background())
		j.currentContext = ctx
		j.currentContextCancel = ctxCancel
		go j.mainLoop(ctx)
		playOnSpeaker = true
	}
	speaker.Unlock()

	if playOnSpeaker {
		speaker.Play(&j.controller)
	}

	slog.Info("jukeboxImplementation: Play completed.")
	return nil
}

func (j *jukeboxImplementation) Pause() error {
	if j.controller.Paused {
		return errors.New("jukebox is not running")
	}
	slog.Info("jukeboxImplementation: Pause called.")

	speaker.Lock()
	j.controller.Paused = true
	speaker.Unlock()

	slog.Info("jukeboxImplementation: Pause completed.")
	return nil
}

func (j *jukeboxImplementation) Stop() error {
	if j.controller.Paused {
		return errors.New("jukebox is not running")
	}
	slog.Info("jukeboxImplementation: Stop called.")

	speaker.Lock()
	j.controller.Paused = true
	j.controller.Streamer = nil
	if j.currentContextCancel != nil {
		j.currentContextCancel()
		j.currentContextCancel = nil
	}
	speaker.Unlock()

	slog.Info("jukeboxImplementation: Stop completed.")
	return nil
}

func (j *jukeboxImplementation) mainLoop(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	default:
	}
}

var _ beep.Streamer = (*jukeboxImplementation)(nil)

func (j *jukeboxImplementation) Stream(samples [][2]float64) (n int, ok bool) {
	//slog.Info("jukeboxImplementation: Stream called.")
	select {
	case <-j.currentContext.Done():
		slog.Info("jukeboxImplementation: context done.")
		return 0, false
	default:
	}

	if j.currentStream == nil {
		//slog.Info("jukeboxImplementation: streamer is nil.  Returning true.")
		slog.Info("jukeboxImplementation: starting next stream.")
		err := j.Next()
		if err != nil {
			slog.Error("jukeboxImplementation: error starting next stream.", "error", err)
			return 0, false
		}
		return len(samples), true
	}

	n, ok = j.currentStream.Stream(samples)
	if n == 0 && ok == false {
		// The stream is over.  Start the next one.
		slog.Info("jukeboxImplementation: stream is over.")
		j.currentStream = nil
	}
	return n, ok
}

func (j *jukeboxImplementation) Err() error {
	if j.currentStream == nil {
		slog.Info("jukeboxImplementation: streamer is nil.")
		return nil
	}
	return j.currentStream.Err()
}
