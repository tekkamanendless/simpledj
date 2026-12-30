package demo

import (
	"time"

	"github.com/tekkamanendless/restapiclient"
	"github.com/tekkamanendless/simpledj"
)

type JukeboxModel struct {
	IsPlaying            bool
	CurrentQueuePosition int
	QueueLength          int
	Queue                []simpledj.JukeboxEntry
	CurrentSongTitle     string
	CurrentPosition      time.Duration
	CurrentLength        time.Duration
	Volume               float64
	Speed                float64
}

var jukeboxModel = &JukeboxModel{}

var globalRestClient restapiclient.Client
