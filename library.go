package simpledj

import "time"

type LibraryConfig struct {
	Directory  string
	Extensions []string
	Tags       []string
}

type LibraryEntry struct {
	Path     string
	Title    string
	Tags     []string
	BPM      []uint
	Duration time.Duration
}

type SearchInput struct {
	Query       string
	Tags        []string
	MinBPM      uint
	MaxBPM      uint
	MinDuration time.Duration
	MaxDuration time.Duration
}

type Library interface {
	GetEntries() ([]LibraryEntry, error)
	Search(SearchInput) ([]LibraryEntry, error)
}
