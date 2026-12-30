package api

import (
	"context"

	"github.com/tekkamanendless/restfulwrapper"
	"github.com/tekkamanendless/simpledj"
)

type APILibrary struct {
	Library simpledj.Library
}

type SongsMeta struct {
	restfulwrapper.HTTPMethodGET
	_ string `api:"httppath:/songs"`
}

type SongsOutput struct {
	Songs []simpledj.LibraryEntry `json:"songs"`
}

func (m *APILibrary) Songs(ctx context.Context, meta SongsMeta) (output SongsOutput, err error) {
	entries, err := m.Library.GetEntries()
	if err != nil {
		return output, err
	}
	output.Songs = entries
	return output, nil
}
