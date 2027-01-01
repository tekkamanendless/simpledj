package simpledj

import (
	"bytes"
	"context"
	"encoding/json"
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
	stateFile     string

	mutex                 sync.Mutex
	controller            beep.Ctrl
	currentResampleStream beep.Streamer
	currentOriginalStream beep.StreamSeeker
	currentOriginalFormat beep.Format
	currentPosition       time.Duration
	currentLength         time.Duration
	currentContext        context.Context
	currentContextCancel  context.CancelFunc

	queue                []JukeboxEntry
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
	StateFile     string
}

func NewJukebox(config JukeboxConfig) (Jukebox, error) {
	j := &jukeboxImplementation{
		sampleRate:    config.SampleRate,
		eventCallback: config.EventCallback,
		stateFile:     config.StateFile,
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

	err := j.unsafeLoadStateFromFile()
	if err != nil {
		slog.Error("NewJukebox: error loading state from file.", "err", err)
	}

	return j, nil
}

type JukeboxState struct {
	Version string `json:"version"`

	CurrentQueuePosition int            `json:"currentQueuePosition"`
	CurrentPosition      time.Duration  `json:"currentPosition"`
	Queue                []JukeboxEntry `json:"queue"`
	Volume               float64        `json:"volume"`
	Speed                float64        `json:"speed"`
	IsPaused             bool           `json:"isPaused"`
}

func (j *jukeboxImplementation) unsafeLoadStateFromFile() error {
	if j.stateFile == "" {
		return nil
	}

	contents, err := os.ReadFile(j.stateFile)
	if err != nil {
		return fmt.Errorf("error reading state file: %w", err)
	}

	var state JukeboxState
	err = json.Unmarshal(contents, &state)
	if err != nil {
		return fmt.Errorf("error unmarshalling state: %w", err)
	}

	if state.Version != "1.0" {
		return fmt.Errorf("unsupported state version: %s", state.Version)
	}

	j.queue = state.Queue
	for i := range j.queue {
		j.queue[i].Index = i
		j.queue[i].IsPlaying = false

		if j.queue[i].Path == "" {
			j.queue[i].IsBroken = true
		}
	}

	j.unsafeSetCurrentQueuePosition(0, state.CurrentQueuePosition)
	j.unsafeSeek(state.CurrentPosition)

	j.volume = state.Volume // TODO: Do this correctly.
	j.speed = state.Speed   // TODO: Do this correctly.
	//j.controller.Paused = state.IsPaused // TODO: Do this correctly.
	return nil
}

func (j *jukeboxImplementation) unsafeSaveStateToFile() error {
	if j.stateFile == "" {
		return nil
	}

	state := JukeboxState{
		Version:              "1.0",
		CurrentQueuePosition: j.currentQueuePosition,
		CurrentPosition:      j.currentPosition,
		Queue:                j.queue,
		Volume:               j.volume,
		Speed:                j.speed,
		IsPaused:             j.controller.Paused,
	}

	contents, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("error marshalling state: %w", err)
	}

	return os.WriteFile(j.stateFile, contents, 0644)
}

func (j *jukeboxImplementation) CurrentPosition() time.Duration {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.currentPosition
}

func (j *jukeboxImplementation) CurrentLength() time.Duration {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.currentLength
}

func (j *jukeboxImplementation) CurrentQueuePosition() int {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.currentQueuePosition
}

func (j *jukeboxImplementation) Queue() []JukeboxEntry {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	result := make([]JukeboxEntry, len(j.queue))
	copy(result, j.queue)
	return result
}

func (j *jukeboxImplementation) unsafeNotifyEvent(event string, tags ...EventTag) {
	if j.eventCallback != nil {
		j.eventCallback(event, tags...)
	}
}

func (j *jukeboxImplementation) AddToQueue(entries ...LibraryEntry) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.unsafeAddToQueueAt(len(j.queue), entries...)
}

func (j *jukeboxImplementation) AddToQueueNext(entries ...LibraryEntry) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.unsafeAddToQueueAt(j.currentQueuePosition+1, entries...)
}

func (j *jukeboxImplementation) AddToQueueAt(position int, entries ...LibraryEntry) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.unsafeAddToQueueAt(position, entries...)
}

func (j *jukeboxImplementation) unsafeAddToQueueAt(position int, entries ...LibraryEntry) error {
	if position < 0 || position > len(j.queue) {
		return errors.New("position out of range")
	}

	newQueue := make([]JukeboxEntry, 0, len(j.queue)+len(entries))
	newQueue = append(newQueue, j.queue[:position]...)
	for _, entry := range entries {
		newQueue = append(newQueue, JukeboxEntry{
			Path:      entry.Path,
			Title:     entry.Title,
			Tags:      entry.Tags,
			BPM:       entry.BPM,
			Duration:  entry.Duration,
			Index:     len(newQueue),
			IsPlaying: false,
			IsSkipped: false,
			IsBroken:  false,
		})
	}
	newQueue = append(newQueue, j.queue[position:]...)
	for i := range newQueue {
		newQueue[i].Index = i
	}
	j.queue = newQueue
	if j.currentQueuePosition >= 0 && j.currentQueuePosition >= position {
		j.currentQueuePosition += len(entries)
	}

	j.unsafeNotifyEvent(EventQueueChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "length", Value: len(j.queue)},
	)
	j.unsafeSaveStateToFile()
	return nil
}

func (j *jukeboxImplementation) RemoveFromQueue(index int) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	if index < 0 || index >= len(j.queue) {
		return errors.New("index out of range")
	}

	songChanged := false
	if index < j.currentQueuePosition {
		j.currentQueuePosition--
	} else if index == j.currentQueuePosition {
		songChanged = true
		if index == len(j.queue)-1 {
			j.currentQueuePosition = -1
		}
	}

	j.queue = slices.Delete(j.queue, index, index+1)
	for i := index; i < len(j.queue); i++ {
		j.queue[i].Index--
	}

	if j.currentQueuePosition < 0 {
		j.unsafeSetCurrentQueuePosition(-1, 0)
	} else if songChanged {
		j.unsafeSetCurrentQueuePosition(0, j.currentQueuePosition)
	}

	j.unsafeNotifyEvent(EventQueueChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "length", Value: len(j.queue)},
	)
	j.unsafeSaveStateToFile()
	return nil
}

func (j *jukeboxImplementation) SkipQueuePosition(index int) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	if index < 0 || index >= len(j.queue) {
		return errors.New("index out of range")
	}
	j.queue[index].IsSkipped = true
	if index == j.currentQueuePosition {
		err := j.unsafeSetCurrentQueuePosition(j.currentQueuePosition, 1)
		if err != nil {
			return err
		}
	}

	j.unsafeNotifyEvent(EventQueueChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "length", Value: len(j.queue)},
	)
	j.unsafeSaveStateToFile()
	return nil
}

func (j *jukeboxImplementation) ClearQueue() error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	j.queue = []JukeboxEntry{}

	j.unsafeSetCurrentQueuePosition(-1, 0)

	j.unsafeNotifyEvent(EventQueueChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "length", Value: len(j.queue)},
	)
	j.unsafeSaveStateToFile()
	return nil
}

// unsafeSetCurrentQueuePosition sets the current queue position to the position offset by amount.
//
// In general, offset should be the current queue position, and amount should be -1 for previous and 1 for next.
// However, to reset the queue position, use an offset of -1 and an amount of 0.
func (j *jukeboxImplementation) unsafeSetCurrentQueuePosition(offset int, amount int) error {
	slog.Info("jukeboxImplementation: unsafeSetCurrentQueuePosition: Called.", "offset", offset, "amount", amount, "currentQueuePosition", j.currentQueuePosition)

	originalQueuePosition := j.currentQueuePosition

	position := -1
	if offset < 0 {
		position = -1
	} else {
		position = offset + amount
		if position < 0 {
			position = -1
		}
		if position >= len(j.queue) {
			position = -1
		}
	}

	j.currentQueuePosition = position
	//if originalQueuePosition != j.currentQueuePosition {
	{
		if j.currentQueuePosition < 0 {
			j.currentResampleStream = nil
			j.currentOriginalStream = nil
			j.currentPosition = 0
			j.currentLength = 0
			speaker.Suspend()
			speaker.Lock()
			j.controller.Paused = true
			speaker.Unlock()

			j.unsafeNotifyEvent(EventPlayingChanged,
				EventTag{Name: "playing", Value: !j.controller.Paused},
			)
			j.unsafeNotifyEvent(EventSongChanged,
				EventTag{Name: "position", Value: j.currentQueuePosition},
				EventTag{Name: "title", Value: ""},
			)
			j.unsafeNotifyEvent(EventPositionChanged,
				EventTag{Name: "position", Value: 0},
				EventTag{Name: "length", Value: 0},
			)
		} else {
			err := j.unsafeLoadSongAtCurrentQueuePosition()
			if err != nil {
				j.queue[j.currentQueuePosition].IsBroken = true
			} else {
				if originalQueuePosition >= 0 {
					j.queue[originalQueuePosition].IsPlaying = false
				}
				j.queue[j.currentQueuePosition].IsPlaying = true
			}

			j.unsafeNotifyEvent(EventQueueChanged,
				EventTag{Name: "position", Value: j.currentQueuePosition},
				EventTag{Name: "length", Value: len(j.queue)},
			)

			// If the current song is skipped or broken, skip to the next song.
			if j.queue[j.currentQueuePosition].IsSkipped || j.queue[j.currentQueuePosition].IsBroken {
				return j.unsafeSetCurrentQueuePosition(j.currentQueuePosition, amount) // Use "amount" so that we preserve the direction of the move.
			}
		}
	}
	j.unsafeSaveStateToFile()
	return nil
}

func (j *jukeboxImplementation) SetCurrentQueuePosition(position int) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	slog.Info("jukeboxImplementation: SetCurrentQueuePosition called.", "currentQueuePosition", j.currentQueuePosition)

	return j.unsafeSetCurrentQueuePosition(0, position)
}

func (j *jukeboxImplementation) Previous() error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	slog.Info("jukeboxImplementation: Previous called.", "currentQueuePosition", j.currentQueuePosition)

	if j.currentQueuePosition < 0 {
		return j.unsafeSetCurrentQueuePosition(0, 0)
	}
	if j.currentQueuePosition == 0 {
		return fmt.Errorf("no previous song")
	}

	return j.unsafeSetCurrentQueuePosition(j.currentQueuePosition, -1)
}

func (j *jukeboxImplementation) Next() error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	slog.Info("jukeboxImplementation: Next called.", "currentQueuePosition", j.currentQueuePosition)

	if j.currentQueuePosition < 0 {
		return j.unsafeSetCurrentQueuePosition(0, 0)
	}
	if j.currentQueuePosition >= len(j.queue)-1 {
		return errors.New("no next song")
	}

	return j.unsafeSetCurrentQueuePosition(j.currentQueuePosition, 1)
}

func (j *jukeboxImplementation) unsafeLoadSongAtCurrentQueuePosition() error {
	slog.Info("jukeboxImplementation: loading song.", "currentQueuePosition", j.currentQueuePosition)

	if j.currentQueuePosition < 0 {
		return errors.New("no song is currently playing")
	}
	if j.currentQueuePosition >= len(j.queue) {
		return errors.New("invalid current queue position")
	}
	song := j.queue[j.currentQueuePosition]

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

	j.unsafeNotifyEvent(EventSongChanged,
		EventTag{Name: "position", Value: j.currentQueuePosition},
		EventTag{Name: "title", Value: j.queue[j.currentQueuePosition].Title},
	)
	j.unsafeNotifyEvent(EventPositionChanged,
		EventTag{Name: "position", Value: j.currentPosition},
		EventTag{Name: "length", Value: j.currentLength},
	)

	slog.Info("jukeboxImplementation: song loaded.", "song", song)
	return nil
}

func (j *jukeboxImplementation) Skip(duration time.Duration) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.unsafeSeek(j.currentPosition + duration)
}

func (j *jukeboxImplementation) Seek(position time.Duration) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.unsafeSeek(position)
}

func (j *jukeboxImplementation) unsafeSeek(position time.Duration) error {
	if j.currentResampleStream == nil {
		return errors.New("no song is currently playing")
	}

	slog.Debug("jukeboxImplementation: skipping within song.", "position", position)

	desiredPosition := j.currentOriginalFormat.SampleRate.N(position)
	if desiredPosition < 0 {
		desiredPosition = 0
	}
	if desiredPosition >= j.currentOriginalStream.Len() {
		desiredPosition = j.currentOriginalStream.Len() - 1
	}

	slog.Debug("jukeboxImplementation: seeking to position.", "desiredPosition", desiredPosition, "desiredPositionDuration", j.currentOriginalFormat.SampleRate.D(desiredPosition), "length", j.currentOriginalStream.Len())
	err := j.currentOriginalStream.Seek(desiredPosition)
	if err != nil {
		return fmt.Errorf("error skipping song: %w", err)
	}

	resampledStream := beep.Resample(4, j.currentOriginalFormat.SampleRate, j.sampleRate, j.currentOriginalStream)
	j.currentResampleStream = resampledStream

	j.currentPosition = j.currentOriginalFormat.SampleRate.D(desiredPosition).Truncate(time.Second)
	slog.Debug("jukeboxImplementation: currentDuration.", "duration", j.currentPosition)

	j.unsafeNotifyEvent(EventPositionChanged,
		EventTag{Name: "position", Value: j.currentPosition},
		EventTag{Name: "length", Value: j.currentLength},
	)

	return nil
}

func (j *jukeboxImplementation) Volume() float64 {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.volume
}

func (j *jukeboxImplementation) SetVolume(volume float64) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	j.volume = volume
	return nil
}

func (j *jukeboxImplementation) Speed() float64 {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.speed
}

func (j *jukeboxImplementation) SetSpeed(speed float64) error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	j.speed = speed
	return nil
}

func (j *jukeboxImplementation) IsPaused() bool {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	return j.controller.Paused
}

func (j *jukeboxImplementation) Play() error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	slog.Info("jukeboxImplementation: Play: Called.", "currentQueuePosition", j.currentQueuePosition)

	if !j.controller.Paused {
		return errors.New("jukebox is already running")
	}

	speaker.Resume()
	speaker.Lock()
	j.controller.Paused = false
	playOnSpeaker := false
	if j.controller.Streamer == nil {
		slog.Info("jukeboxImplementation: Play: Streamer is nil.  Creating a new one.")
		j.controller.Streamer = j
		ctx, ctxCancel := context.WithCancel(context.Background())
		j.currentContext = ctx
		j.currentContextCancel = ctxCancel
		go j.mainLoop(ctx)
		playOnSpeaker = true
	}
	speaker.Unlock()

	slog.Info("jukeboxImplementation: Play: Speaker work done.", "playOnSpeaker", playOnSpeaker)
	if playOnSpeaker {
		slog.Info("jukeboxImplementation: Play: Playing on speaker.")
		//speaker.Lock()
		speaker.Play(&j.controller)
		//		speaker.Unlock()
		slog.Info("jukeboxImplementation: Play: Playing on speaker complete.")
	}

	j.unsafeNotifyEvent(EventPlayingChanged,
		EventTag{Name: "playing", Value: !j.controller.Paused},
	)

	if j.currentQueuePosition < 0 {
		slog.Info("jukeboxImplementation: Play: Setting current queue position to 0.")
		j.unsafeSetCurrentQueuePosition(0, 0)
	}

	slog.Info("jukeboxImplementation: Play: Completed.")
	return nil
}

func (j *jukeboxImplementation) Pause() error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	slog.Info("jukeboxImplementation: Pause called.", "currentQueuePosition", j.currentQueuePosition)

	if j.controller.Paused {
		return errors.New("jukebox is not running")
	}

	speaker.Suspend()
	speaker.Lock()
	j.controller.Paused = true
	speaker.Unlock()

	j.unsafeNotifyEvent(EventPlayingChanged,
		EventTag{Name: "playing", Value: !j.controller.Paused},
	)

	slog.Info("jukeboxImplementation: Pause completed.")
	return nil
}

func (j *jukeboxImplementation) Stop() error {
	j.mutex.Lock()
	defer j.mutex.Unlock()

	if j.controller.Paused && j.controller.Streamer == nil {
		return errors.New("jukebox is not running")
	}
	slog.Info("jukeboxImplementation: Stop called.")

	speaker.Suspend()
	speaker.Lock()
	j.controller.Paused = true
	j.controller.Streamer = nil
	if j.currentContextCancel != nil {
		j.currentContextCancel()
		j.currentContextCancel = nil
	}
	speaker.Unlock()

	j.unsafeNotifyEvent(EventPlayingChanged,
		EventTag{Name: "playing", Value: !j.controller.Paused},
	)

	slog.Info("jukeboxImplementation: Stop completed.")
	return nil
}

// TODO: We can probably get rid of this entirely, but I want to leave it here for a little bit longer in case it's relevant.
func (j *jukeboxImplementation) mainLoop(ctx context.Context) {
	slog.Info("jukeboxImplementation: mainLoop: Started.")

	for ctx.Err() == nil {
		select {
		case <-ctx.Done():
			slog.Info("jukeboxImplementation: mainLoop: Context is done.", "error", ctx.Err())
			return
		}
	}

	slog.Info("jukeboxImplementation: mainLoop: Done.")
}

var _ beep.Streamer = (*jukeboxImplementation)(nil)

var debugStream = false

func (j *jukeboxImplementation) Stream(samples [][2]float64) (n int, ok bool) {
	if debugStream {
		slog.Debug("jukeboxImplementation: Stream called.", "samples", len(samples))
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
		if j.currentQueuePosition+1 < len(j.queue) {
			err := j.unsafeSetCurrentQueuePosition(j.currentQueuePosition, 1)
			if err != nil {
				slog.Error("jukeboxImplementation: error starting next stream.", "error", err)
				return 0, false
			}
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
		j.unsafeNotifyEvent(EventPositionChanged,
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
	j.mutex.Lock()
	defer j.mutex.Unlock()

	if j.currentResampleStream == nil {
		if debugStream {
			slog.Debug("jukeboxImplementation: streamer is nil.")
		}
		return nil
	}
	return j.currentResampleStream.Err()
}
