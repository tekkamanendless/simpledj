package simpledj

type Jukebox interface {
	IsPaused() bool

	Play() error
	Pause() error
	Stop() error

	Next() error
	Previous() error

	CurrentQueuePosition() (int, error)
	Queue() ([]LibraryEntry, error)

	AddToQueue(entries ...LibraryEntry) error
	RemoveFromQueue(index int) error
	ClearQueue() error

	Volume() int
	SetVolume(volume int) error
}
