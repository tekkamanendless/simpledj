package simpledj

import "time"

type Jukebox interface {
	// IsPaused returns true if the current song is paused.
	IsPaused() bool

	// Play starts playing the current song.
	Play() error
	// Pause pauses the current song.
	Pause() error
	// Stop stops the current song.
	Stop() error

	// Previous moves back to the previous song in the queue.
	Previous() error
	// Next moves on to the next song in the queue.
	Next() error

	// Seek to a particular position in the current song.
	Seek(time.Duration) error
	// Skip forward or backward by a particular duration.
	Skip(time.Duration) error

	// CurrentPosition returns the current position in the current song.
	CurrentPosition() time.Duration
	// CurrentLength returns the length of the current song.
	CurrentLength() time.Duration

	// CurrentQueuePosition returns the current position in the queue.
	// If no position has been selected, or if the queue has fully completed, then this will return -1.
	CurrentQueuePosition() int
	// SetCurrentQueuePosition sets the current position in the queue.
	SetCurrentQueuePosition(position int) error
	// Queue returns a copy of the current queue.
	Queue() []JukeboxEntry

	AddToQueue(entries ...LibraryEntry) error
	AddToQueueNext(entries ...LibraryEntry) error
	AddToQueueAt(position int, entries ...LibraryEntry) error
	RemoveFromQueue(index int) error
	SkipQueuePosition(index int) error
	ClearQueue() error

	Volume() float64
	SetVolume(volume float64) error

	Speed() float64
	SetSpeed(speed float64) error
}

type JukeboxEntry struct {
	// These fields are the same as LibraryEntry.
	Path     string        `json:"path"`
	Title    string        `json:"title"`
	Tags     []string      `json:"tags"`
	BPM      []uint        `json:"bpm"`
	Duration time.Duration `json:"duration"`

	// These fields are specific to the Jukebox.
	Index     int  `json:"index"`      // This is the position of the entry in the queue.
	IsPlaying bool `json:"is_playing"` // Whether the entry is currently playing.
	IsSkipped bool `json:"is_skipped"` // Whether the entry has been skipped.
	IsBroken  bool `json:"is_broken"`  // Whether the entry is broken.
}
