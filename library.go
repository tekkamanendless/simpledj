package simpledj

import "time"

type LibraryEntry struct {
	Path     string        `json:"path"`
	Title    string        `json:"title"`
	Tags     []string      `json:"tags"`
	BPM      []uint        `json:"bpm"`
	Duration time.Duration `json:"duration"`
}

type SearchInput struct {
	Query       string        `json:"query"`
	Tags        []string      `json:"tags"`
	MinBPM      uint          `json:"min_bpm"`
	MaxBPM      uint          `json:"max_bpm"`
	MinDuration time.Duration `json:"min_duration"`
	MaxDuration time.Duration `json:"max_duration"`
}

type Library interface {
	GetEntries() ([]LibraryEntry, error)
	Search(SearchInput) ([]LibraryEntry, error)
}
