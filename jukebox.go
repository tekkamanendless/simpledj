package simpledj

import "time"

type Jukebox interface {
	IsPaused() bool

	Play() error
	Pause() error
	Stop() error

	Next() error
	Previous() error

	Skip(time.Duration) error

	CurrentPosition() time.Duration
	CurrentLength() time.Duration

	// CurrentQueuePosition returns the current position in the queue.
	// If no position has been selected, or if the queue has fully completed, then this will return -1.
	CurrentQueuePosition() int
	// Queue returns a copy of the current queue.
	Queue() []LibraryEntry

	AddToQueue(entries ...LibraryEntry) error
	RemoveFromQueue(index int) error
	ClearQueue() error

	Volume() float64
	SetVolume(volume float64) error

	Speed() float64
	SetSpeed(speed float64) error
}
