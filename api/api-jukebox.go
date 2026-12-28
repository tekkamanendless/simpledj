package api

import (
	"context"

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
