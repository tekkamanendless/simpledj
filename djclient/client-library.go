package djclient

import (
	"context"
	"net/http"

	"github.com/tekkamanendless/restapiclient"
	"github.com/tekkamanendless/simpledj"
	"github.com/tekkamanendless/simpledj/api"
)

type DJClientLibrary struct {
	restClient restapiclient.Client
}

func (c *DJClientLibrary) GetSongs(ctx context.Context) ([]simpledj.LibraryEntry, error) {
	var output api.SongsOutput
	err := c.restClient.Do(ctx, http.MethodGet, "/api/v1/library/songs", nil, &output)
	if err != nil {
		return nil, err
	}
	return output.Songs, nil
}
