package api

import (
	"context"
	"time"

	"github.com/tekkamanendless/restfulwrapper"
	"github.com/tekkamanendless/simpledj"
)

type APIJukebox struct {
	Jukebox simpledj.Jukebox
}

type StatusMeta struct {
	restfulwrapper.HTTPMethodGET
	_ string `api:"httppath:/status"`
}

type StatusOutput struct {
	IsPlaying            bool          `json:"is_playing"`
	CurrentQueuePosition int           `json:"current_queue_position"`
	QueueLength          int           `json:"queue_length"`
	CurrentSongTitle     string        `json:"current_song_title"`
	CurrentPosition      time.Duration `json:"current_position"`
	CurrentLength        time.Duration `json:"current_length"`
	Volume               float64       `json:"volume"`
	Speed                float64       `json:"speed"`
}

func (m *APIJukebox) Status(ctx context.Context, meta StatusMeta) (output StatusOutput, err error) {
	currentQueuePosition := m.Jukebox.CurrentQueuePosition()
	queue := m.Jukebox.Queue()

	output.IsPlaying = !m.Jukebox.IsPaused()
	output.CurrentQueuePosition = m.Jukebox.CurrentQueuePosition()
	output.QueueLength = len(m.Jukebox.Queue())
	if currentQueuePosition >= 0 && currentQueuePosition < len(queue) {
		output.CurrentSongTitle = queue[currentQueuePosition].Title
	}
	output.CurrentPosition = m.Jukebox.CurrentPosition()
	output.CurrentLength = m.Jukebox.CurrentLength()
	output.Volume = m.Jukebox.Volume()
	output.Speed = m.Jukebox.Speed()
	return output, nil
}

type PlayMeta struct {
	restfulwrapper.HTTPMethodPOST
	_ string `api:"httppath:/play"`
}

func (m *APIJukebox) Play(ctx context.Context, meta PlayMeta) error {
	if !m.Jukebox.IsPaused() {
		return nil
	}

	err := m.Jukebox.Play()
	if err != nil {
		return err
	}
	return nil
}

type PauseMeta struct {
	restfulwrapper.HTTPMethodPOST
	_ string `api:"httppath:/pause"`
}

func (m *APIJukebox) Pause(ctx context.Context, meta PauseMeta) error {
	if m.Jukebox.IsPaused() {
		return nil
	}

	err := m.Jukebox.Pause()
	if err != nil {
		return err
	}
	return nil
}

type StopMeta struct {
	restfulwrapper.HTTPMethodPOST
	_ string `api:"httppath:/stop"`
}

func (m *APIJukebox) Stop(ctx context.Context, meta StopMeta) error {
	err := m.Jukebox.Stop()
	if err != nil {
		return err
	}
	return nil
}

type NextMeta struct {
	restfulwrapper.HTTPMethodPOST
	_ string `api:"httppath:/next"`
}

func (m *APIJukebox) Next(ctx context.Context, meta NextMeta) error {
	err := m.Jukebox.Next()
	if err != nil {
		return err
	}
	return nil
}

type PreviousMeta struct {
	restfulwrapper.HTTPMethodPOST
	_ string `api:"httppath:/previous"`
}

func (m *APIJukebox) Previous(ctx context.Context, meta PreviousMeta) error {
	err := m.Jukebox.Previous()
	if err != nil {
		return err
	}
	return nil
}

type SeekMeta struct {
	restfulwrapper.HTTPMethodPOST
	_        string   `api:"httppath:/seek"`
	Position Duration `api:"query:position"`
}

func (m *APIJukebox) Seek(ctx context.Context, meta SeekMeta) error {
	err := m.Jukebox.Seek(time.Duration(meta.Position))
	if err != nil {
		return err
	}
	return nil
}

type SkipMeta struct {
	restfulwrapper.HTTPMethodPOST
	_        string   `api:"httppath:/skip"`
	Duration Duration `api:"query:duration"`
}

func (m *APIJukebox) Skip(ctx context.Context, meta SkipMeta) error {
	err := m.Jukebox.Skip(time.Duration(meta.Duration))
	if err != nil {
		return err
	}
	return nil
}

type QueueMeta struct {
	restfulwrapper.HTTPMethodGET
	_ string `api:"httppath:/queue"`
}

type QueueOutput struct {
	Queue []simpledj.JukeboxEntry `json:"queue"`
}

func (m *APIJukebox) Queue(ctx context.Context, meta QueueMeta) (output QueueOutput, err error) {
	output.Queue = m.Jukebox.Queue()
	return output, nil
}

type SetCurrentQueuePositionMeta struct {
	restfulwrapper.HTTPMethodPOST
	_        string `api:"httppath:/set-current-queue-position"`
	Position int    `api:"query:position"`
}

func (m *APIJukebox) SetCurrentQueuePosition(ctx context.Context, meta SetCurrentQueuePositionMeta) error {
	err := m.Jukebox.SetCurrentQueuePosition(meta.Position)
	if err != nil {
		return err
	}
	return nil
}

type AddToQueueMeta struct {
	restfulwrapper.HTTPMethodPOST
	_       string                  `api:"httppath:/add-to-queue"`
	Entries []simpledj.LibraryEntry `api:"body"`
}

func (m *APIJukebox) AddToQueue(ctx context.Context, meta AddToQueueMeta) error {
	err := m.Jukebox.AddToQueue(meta.Entries...)
	if err != nil {
		return err
	}
	return nil
}

type AddToQueueNextMeta struct {
	restfulwrapper.HTTPMethodPOST
	_       string                  `api:"httppath:/add-to-queue-next"`
	Entries []simpledj.LibraryEntry `api:"body"`
}

func (m *APIJukebox) AddToQueueNext(ctx context.Context, meta AddToQueueNextMeta) error {
	err := m.Jukebox.AddToQueueNext(meta.Entries...)
	if err != nil {
		return err
	}
	return nil
}

type RemoveFromQueueMeta struct {
	restfulwrapper.HTTPMethodPOST
	_        string `api:"httppath:/remove-from-queue"`
	Position int    `api:"query:position"`
}

func (m *APIJukebox) RemoveFromQueue(ctx context.Context, meta RemoveFromQueueMeta) error {
	err := m.Jukebox.RemoveFromQueue(meta.Position)
	if err != nil {
		return err
	}
	return nil
}

type SkipQueuePositionMeta struct {
	restfulwrapper.HTTPMethodPOST
	_        string `api:"httppath:/skip-queue-position"`
	Position int    `api:"query:position"`
}

func (m *APIJukebox) SkipQueuePosition(ctx context.Context, meta SkipQueuePositionMeta) error {
	err := m.Jukebox.SkipQueuePosition(meta.Position)
	if err != nil {
		return err
	}
	return nil
}
