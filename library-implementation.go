package simpledj

import (
	"context"
	"io/fs"
	"log/slog"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type libraryImplementation struct {
	entries []LibraryEntry
}

var _ Library = (*libraryImplementation)(nil)

func (l *libraryImplementation) GetEntries() ([]LibraryEntry, error) {
	return l.entries, nil
}

func (l *libraryImplementation) Search(input SearchInput) ([]LibraryEntry, error) {
	results := []LibraryEntry{}

	for _, entry := range l.entries {
		if len(input.Tags) > 0 {
			match := true
			for _, tag := range input.Tags {
				if !slices.Contains(entry.Tags, tag) {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}

		if input.MinBPM > 0 {
			match := true
			for _, bpm := range entry.BPM {
				if bpm < input.MinBPM {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}

		if input.MaxBPM > 0 {
			match := true
			for _, bpm := range entry.BPM {
				if bpm > input.MaxBPM {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}

		if input.MinDuration > 0 {
			if entry.Duration < input.MinDuration {
				continue
			}
		}

		if input.MaxDuration > 0 {
			if entry.Duration > input.MaxDuration {
				continue
			}
		}

		if len(input.Query) > 0 {
			match := true
			parts := strings.Split(input.Query, " ")
			for _, part := range parts {
				part = strings.TrimSpace(part)
				if part == "" {
					continue
				}
				if !strings.Contains(strings.ToLower(entry.Title), strings.ToLower(part)) {
					match = false
					break
				}
			}
			if !match {
				continue
			}
		}

		results = append(results, entry)
	}

	return results, nil
}

type LibraryConfig struct {
	Directory  string
	Extensions []string
	Tags       []string
}

func NewLibrary(config LibraryConfig) (Library, error) {
	library := &libraryImplementation{
		entries: []LibraryEntry{},
	}

	slog.InfoContext(context.Background(), "Scanning library directory.", "directory", config.Directory)
	var allFiles []string
	err := filepath.WalkDir(config.Directory, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		allFiles = append(allFiles, path)
		return nil
	})
	if err != nil {
		return nil, err
	}
	slog.InfoContext(context.Background(), "Glob complete.", "allFiles", len(allFiles))

	bpmRegexp := regexp.MustCompile(`\b([0-9]+)bpm\b`)

	for _, file := range allFiles {
		if len(config.Extensions) > 0 && !slices.Contains(config.Extensions, filepath.Ext(file)) {
			continue
		}

		entry := LibraryEntry{
			Path:  file,
			Title: filepath.Base(file),
		}

		title := entry.Title
		title = strings.TrimSuffix(title, filepath.Ext(title))
		{
			durationString := filepath.Ext(title)
			if strings.HasPrefix(durationString, ".") {
				durationString = durationString[1:]

				duration, err := time.ParseDuration(durationString)
				if err != nil {
					// Oh well.
					slog.DebugContext(context.Background(), "Failed to parse duration.", "file", file, "err", err)
				} else {
					entry.Duration = duration
					title = strings.TrimSuffix(title, filepath.Ext(title))
				}
			}
		}

		{
			matches := bpmRegexp.FindAllStringSubmatch(file, -1)
			for _, match := range matches {
				bpm, err := strconv.Atoi(match[1])
				if err != nil {
					slog.DebugContext(context.Background(), "Failed to parse BPM.", "file", file, "err", err)
				} else {
					entry.BPM = append(entry.BPM, uint(bpm))
				}
			}
		}

		{
			sections := strings.Split(entry.Title, " - ")
			for _, section := range sections {
				section = strings.TrimSpace(section)
				parts := strings.Split(section, ",")
				for _, part := range parts {
					part = strings.TrimSpace(part)
					if part != "" {
						slog.DebugContext(context.Background(), "Tag.", "part", part)
						if slices.Contains(config.Tags, part) {
							entry.Tags = append(entry.Tags, part)
						}
					}
				}
			}
		}

		entry.Title = title

		slices.Sort(entry.BPM)
		entry.BPM = slices.Compact(entry.BPM)

		slices.Sort(entry.Tags)
		entry.Tags = slices.Compact(entry.Tags)

		library.entries = append(library.entries, entry)
	}

	slices.SortFunc(library.entries, func(a, b LibraryEntry) int {
		return strings.Compare(a.Title, b.Title)
	})

	return library, nil
}
