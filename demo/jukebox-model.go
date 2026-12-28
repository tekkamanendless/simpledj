package demo

import "time"

type JukeboxModel struct {
	IsPlaying            bool
	CurrentQueuePosition int
	QueueLength          int
	CurrentSongTitle     string
	CurrentPosition      time.Duration
	CurrentLength        time.Duration
	Volume               float64
	Speed                float64
}

var jukeboxModel = &JukeboxModel{}
