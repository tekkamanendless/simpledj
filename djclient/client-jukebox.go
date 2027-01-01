package djclient

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/tekkamanendless/restapiclient"
	"github.com/tekkamanendless/simpledj"
	"github.com/tekkamanendless/simpledj/api"
)

type DJClientJukebox struct {
	restClient restapiclient.Client
}

func (c *DJClientJukebox) Queue(ctx context.Context) ([]simpledj.JukeboxEntry, error) {
	var output api.QueueOutput
	err := c.restClient.Do(ctx, http.MethodGet, "/api/v1/jukebox/queue", nil, &output)
	if err != nil {
		return nil, err
	}
	return output.Queue, nil
}

func (c *DJClientJukebox) Status(ctx context.Context) (*api.StatusOutput, error) {
	var output api.StatusOutput
	err := c.restClient.Do(ctx, http.MethodGet, "/api/v1/jukebox/status", nil, &output)
	if err != nil {
		return nil, err
	}
	return &output, nil
}

func (c *DJClientJukebox) Play(ctx context.Context) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/play", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) Pause(ctx context.Context) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/pause", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) Skip(ctx context.Context, duration time.Duration) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/skip?duration="+duration.String(), nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) Seek(ctx context.Context, position time.Duration) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/seek?position="+position.String(), nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) Next(ctx context.Context) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/next", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) Previous(ctx context.Context) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/previous", nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) SetCurrentQueuePosition(ctx context.Context, position int) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/set-current-queue-position?position="+strconv.Itoa(position), nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) AddToQueue(ctx context.Context, entries []simpledj.LibraryEntry) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/add-to-queue", entries, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) AddToQueueNext(ctx context.Context, entries []simpledj.LibraryEntry) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/add-to-queue-next", entries, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) RemoveFromQueue(ctx context.Context, index int) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/remove-from-queue?position="+strconv.Itoa(index), nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}

func (c *DJClientJukebox) SkipQueuePosition(ctx context.Context, index int) error {
	return c.restClient.Do(ctx, http.MethodPost, "/api/v1/jukebox/skip-queue-position?position="+strconv.Itoa(index), nil, nil, restapiclient.OptionHeader("Content-Type", "application/json"))
}
