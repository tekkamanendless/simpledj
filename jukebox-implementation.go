package simpledj

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/tekkamanendless/simpledj/iohelper"
)

type Event struct {
	Type string     `json:"type"`
	Tags []EventTag `json:"tags"`
}

type EventTag struct {
	Name  string `json:"name"`
	Value any    `json:"value"`
}

const (
	EventPositionChanged = "position_changed"
	EventSongChanged     = "song_changed"
	EventQueueChanged    = "queue_changed"
	EventPlayingChanged  = "playing_changed"
)

type jukeboxImplementation struct {
	sampleRate    beep.SampleRate
	eventCallback func(event string, tags ...EventTag)

	mutex                 sync.Mutex
	controller            beep.Ctrl
	currentResampleStream beep.Streamer
	currentOriginalStream beep.StreamSeeker
	currentOriginalFormat beep.Format
	currentPosition       time.Duration
	currentLength         time.Duration
	currentContext        context.Context
	currentContextCancel  context.CancelFunc

	queue                []LibraryEntry
	currentQueuePosition int

	volume float64
	speed  float64
}

var _ Jukebox = (*jukeboxImplementation)(nil)

type JukeboxConfig struct {
	SampleRate    beep.SampleRate
	EventCallback func(event string, tags ...EventTag)
	Volume        float64
	Speed         float64
}

func NewJukebox(config JukeboxConfig) (Jukebox, error) {
	j := &jukeboxImplementation{
		sampleRate:    config.SampleRate,
		eventCallback: config.EventCallback,
		controller: beep.Ctrl{
			Paused: true,
		},
		currentQueuePosition: -1,
		volume:               config.Volume,
		speed:                config.Speed,
	}
	if j.volume < 0.0 {
		j.volume = 0.0
	}
	if j.volume > 1.0 {
		j.volume = 1.0
	}
	if j.speed <= 0.0 {
		j.speed = 1.0
	}

	return j, nil
}

func (j *jukeboxImplementation) CurrentPosition() time.Duration {
	return j.currentPosition
}

func (j *jukeboxImplementation) CurrentLength() time.Duration {
	return j.currentLength
}

func (j *jukeboxImplementation) CurrentQueuePosition() int {
	return j.currentQueuePosition
}

func (j *jukeboxImplementation) Queue() []LibraryEntry {
	result := make([]LibraryEntry, len(j.queue))
	copy(result, j.queue)
	return result
}

func (j *jukeboxImplementation) notifyEvent(event string, tags ...EventTag) {
	if j.eventCallback != nil {
		j.eventCallback(event, tags...)
	}
}

func (j *jukeboxImplementation) AddToQueue(entries ...LibraryEntry) error {
	j.queue = append(j.queue, entries...)
	j.notifyEvent(EventQueueChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "length", Value: len(j.queue)},
	)
	return nil
}

func (j *jukeboxImplementation) RemoveFromQueue(index int) error {
	if index < 0 || index >= len(j.queue) {
		return errors.New("index out of range")
	}
	positionChanged := false
	if index < j.currentQueuePosition {
		j.currentQueuePosition--
		positionChanged = true
	} else if index == j.currentQueuePosition {
		if index == len(j.queue)-1 {
			j.currentQueuePosition = -1
			positionChanged = true
		}
	}
	j.queue = slices.Delete(j.queue, index, index+1)
	j.notifyEvent(EventQueueChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "length", Value: len(j.queue)},
	)

	if positionChanged {
		if j.currentQueuePosition < 0 {
			// TODO: Stop the current song.
		} else {
			err := j.loadSong(j.queue[j.currentQueuePosition])
			if err != nil {
				return fmt.Errorf("error loading song: %w", err)
			}
		}
	}
	return nil
}

func (j *jukeboxImplementation) ClearQueue() error {
	j.queue = []LibraryEntry{}
	j.currentQueuePosition = -1
	j.notifyEvent(EventQueueChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "length", Value: len(j.queue)},
	)
	if j.currentResampleStream != nil {
		// TODO: Stop the current song.
	}

	j.Stop()
	return nil
}

func (j *jukeboxImplementation) Next() error {
	if j.currentQueuePosition >= len(j.queue)-1 {
		return errors.New("no next song")
	}
	if j.currentQueuePosition < 0 {
		j.currentQueuePosition = 0
	} else {
		j.currentQueuePosition++
	}
	slog.Info("jukeboxImplementation: next song selected.", "currentQueuePosition", j.currentQueuePosition)
	err := j.loadSong(j.queue[j.currentQueuePosition])
	if err != nil {
		return fmt.Errorf("error loading song: %w", err)
	}
	return nil
}

func (j *jukeboxImplementation) Previous() error {
	if j.currentQueuePosition <= 0 {
		return errors.New("no previous song")
	}
	j.currentQueuePosition--
	slog.Info("jukeboxImplementation: previous song selected.", "currentQueuePosition", j.currentQueuePosition)
	err := j.loadSong(j.queue[j.currentQueuePosition])
	if err != nil {
		return fmt.Errorf("error loading song: %w", err)
	}
	return nil
}

func (j *jukeboxImplementation) loadSong(song LibraryEntry) error {
	slog.Info("jukeboxImplementation: loading song.", "song", song)

	/*
		h, err := os.Open(song.Path)
		if err != nil {
			return fmt.Errorf("error opening song: %w", err)
		}
			streamer, format, err := mp3.Decode(h)
	*/

	fileContents, err := os.ReadFile(song.Path)
	if err != nil {
		return fmt.Errorf("error reading song file: %w", err)
	}

	streamer, format, err := mp3.Decode(iohelper.NopSeekCloser(bytes.NewReader(fileContents)))
	if err != nil {
		return fmt.Errorf("error decoding song: %w", err)
	}

	slog.Info("jukeboxImplementation: stream info.", "length", streamer.Len())

	resampledStream := beep.Resample(4, format.SampleRate, j.sampleRate, streamer)
	j.currentResampleStream = resampledStream
	j.currentOriginalStream = streamer
	j.currentOriginalFormat = format
	j.currentPosition = 0
	j.currentLength = j.currentOriginalFormat.SampleRate.D(j.currentOriginalStream.Len()).Truncate(time.Second)

	j.notifyEvent(EventSongChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "title", Value: j.queue[j.currentQueuePosition].Title},
	)
	j.notifyEvent(EventPositionChanged,
		EventTag{Name: "position", Value: j.currentPosition},
		EventTag{Name: "length", Value: j.currentLength},
	)

	slog.Info("jukeboxImplementation: song loaded.", "song", song)
	return nil
}

func (j *jukeboxImplementation) Skip(duration time.Duration) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	if j.currentResampleStream == nil {
		return errors.New("no song is currently playing")
	}

	slog.Debug("jukeboxImplementation: skipping within song.", "duration", duration)

	samplesToSkip := j.currentOriginalFormat.SampleRate.N(duration)

	currentPosition := j.currentOriginalStream.Position()
	desiredPosition := currentPosition + samplesToSkip
	if desiredPosition < 0 {
		desiredPosition = 0
	}
	if desiredPosition >= j.currentOriginalStream.Len() {
		desiredPosition = j.currentOriginalStream.Len() - 1
	}

	slog.Debug("jukeboxImplementation: seeking to position.", "currentPosition", currentPosition, "currentPositionDuration", j.currentOriginalFormat.SampleRate.D(currentPosition), "desiredPosition", desiredPosition, "desiredPositionDuration", j.currentOriginalFormat.SampleRate.D(desiredPosition), "length", j.currentOriginalStream.Len())
	err := j.currentOriginalStream.Seek(desiredPosition)
	if err != nil {
		return fmt.Errorf("error skipping song: %w", err)
	}

	resampledStream := beep.Resample(4, j.currentOriginalFormat.SampleRate, j.sampleRate, j.currentOriginalStream)
	j.currentResampleStream = resampledStream

	j.currentPosition = j.currentOriginalFormat.SampleRate.D(desiredPosition).Truncate(time.Second)
	slog.Debug("jukeboxImplementation: currentDuration.", "duration", j.currentPosition)

	j.notifyEvent(EventPositionChanged,
		EventTag{Name: "position", Value: j.currentPosition},
		EventTag{Name: "length", Value: j.currentLength},
	)

	return nil
}

func (j *jukeboxImplementation) Volume() float64 {
	return j.volume
}

func (j *jukeboxImplementation) SetVolume(volume float64) error {
	j.volume = volume
	return nil
}

func (j *jukeboxImplementation) Speed() float64 {
	return j.speed
}

func (j *jukeboxImplementation) SetSpeed(speed float64) error {
	j.speed = speed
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

	slog.Info("jukeboxImplementation: Speaker work done.", "playOnSpeaker", playOnSpeaker)
	if playOnSpeaker {
		slog.Info("jukeboxImplementation: Playing on speaker.")
		speaker.Play(&j.controller)
	}

	j.notifyEvent(EventPlayingChanged,
		EventTag{Name: "playing", Value: !j.controller.Paused},
	)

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

	j.notifyEvent(EventPlayingChanged,
		EventTag{Name: "playing", Value: !j.controller.Paused},
	)

	slog.Info("jukeboxImplementation: Pause completed.")
	return nil
}

func (j *jukeboxImplementation) Stop() error {
	if j.controller.Paused && j.controller.Streamer == nil {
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

	j.notifyEvent(EventPlayingChanged,
		EventTag{Name: "playing", Value: !j.controller.Paused},
	)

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

var debugStream = false

func (j *jukeboxImplementation) Stream(samples [][2]float64) (n int, ok bool) {
	if debugStream {
		slog.Debug("jukeboxImplementation: Stream called.", "currentStream", fmt.Sprintf("%p", j.currentResampleStream), "samples", len(samples))
	}

	j.mutex.Lock()
	defer j.mutex.Unlock()

	if debugStream {
		slog.Debug("jukeboxImplementation: Stream called (unlocked).", "currentStream", fmt.Sprintf("%p", j.currentResampleStream), "samples", len(samples))
	}

	select {
	case <-j.currentContext.Done():
		if debugStream {
			slog.Debug("jukeboxImplementation: context done.")
		}
		return 0, false
	default:
	}

	if j.currentResampleStream == nil {
		if debugStream {
			slog.Debug("jukeboxImplementation: starting next stream.")
		}
		err := j.Next()
		if err != nil {
			slog.Error("jukeboxImplementation: error starting next stream.", "error", err)
			return 0, false
		}
		return len(samples), true
	}

	if debugStream {
		slog.Debug("jukeboxImplementation: streaming from current stream.")
	}
	n, ok = j.currentResampleStream.Stream(samples)
	if debugStream {
		slog.Debug("jukeboxImplementation: stream returned.", "n", n, "ok", ok)
	}

	previousDuration := j.currentPosition
	j.currentPosition = j.currentOriginalFormat.SampleRate.D(j.currentOriginalStream.Position()).Truncate(time.Second)
	if previousDuration != j.currentPosition {
		j.notifyEvent(EventPositionChanged,
			EventTag{Name: "position", Value: j.currentPosition},
			EventTag{Name: "length", Value: j.currentLength},
		)
	}

	if n == 0 && ok == false {
		// The stream is over.  Start the next one.
		if debugStream {
			slog.Debug("jukeboxImplementation: stream is over.")
		}
		j.currentResampleStream = nil
		return len(samples), true
	}
	if n < len(samples) {
		if debugStream {
			slog.Debug("jukeboxImplementation: stream returned less samples than requested.", "n", n, "samples", len(samples))
			slog.Debug("jukeboxImplementation: treating stream as over.")
		}
		j.currentResampleStream = nil
		n = len(samples)
	}
	if debugStream {
		slog.Debug("jukeboxImplementation: Stream done.", "n", n, "ok", ok)
	}
	return n, ok
}

func (j *jukeboxImplementation) Err() error {
	if j.currentResampleStream == nil {
		if debugStream {
			slog.Debug("jukeboxImplementation: streamer is nil.")
		}
		return nil
	}
	return j.currentResampleStream.Err()
}
