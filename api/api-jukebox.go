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

type PlayMeta struct {
	restfulwrapper.HTTPMethodPOST
	_ string `api:"httppath:/play"`
}

func (m *APIJukebox) Play(ctx context.Context, meta PlayMeta) error {
	if !m.Jukebox.IsPaused() {
		err := m.Jukebox.Pause()
		if err != nil {
			return err
		}
	} else {
		err := m.Jukebox.Play()
		if err != nil {
			return err
		}
	}
	return nil
}

type PauseMeta struct {
	restfulwrapper.HTTPMethodPOST
	_ string `api:"httppath:/pause"`
}

func (m *APIJukebox) Pause(ctx context.Context, meta PauseMeta) error {
	if !m.Jukebox.IsPaused() {
		err := m.Jukebox.Pause()
		if err != nil {
			return err
		}
	} else {
		err := m.Jukebox.Play()
		if err != nil {
			return err
		}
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
	Duration Duration `api:"query:duration"`
}

type Duration time.Duration

func (d *Duration) ParseString(input string) error {
	duration, err := time.ParseDuration(input)
	if err != nil {
		return err
	}
	*d = Duration(duration)
	return nil
}

func (m *APIJukebox) Seek(ctx context.Context, meta SeekMeta) error {
	err := m.Jukebox.Skip(time.Duration(meta.Duration))
	if err != nil {
		return err
	}
	return nil
}
