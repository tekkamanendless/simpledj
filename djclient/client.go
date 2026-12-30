package djclient

import (
	"github.com/tekkamanendless/restapiclient"
)

type DJClient struct {
	restClient restapiclient.Client
}

func New(baseURL string) *DJClient {
	return &DJClient{
		restClient: restapiclient.New(
			restapiclient.OptionBaseURL(baseURL),
		),
	}
}

func (c *DJClient) Jukebox() *DJClientJukebox {
	return &DJClientJukebox{
		restClient: c.restClient,
	}
}

func (c *DJClient) Library() *DJClientLibrary {
	return &DJClientLibrary{
		restClient: c.restClient,
	}
}
