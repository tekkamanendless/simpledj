package demo

import (
	"github.com/go-app-blazar/blazar/blazar"
	"github.com/go-app-blazar/router"
	"github.com/go-app-blazar/tabler-font"
	"github.com/maxence-charriere/go-app/v11/pkg/app"
)

func Routes() []router.Route {
	return []router.Route{
		{
			Path: "/",
			Layout: func() router.Layout {
				return &Layout{}
			},
			Children: []router.Route{
				{
					Path: "/",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Home",
						blazar.RouteMetaIcon:  tabler.IconOutlineHome,
					},
					Component: func() app.Composer {
						return &IndexPage{}
					},
				},
				{
					Path: "/jukebox",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Jukebox",
						blazar.RouteMetaIcon:  tabler.IconOutlineMusic,
					},
					Component: func() app.Composer {
						return &JukeboxPage{}
					},
				},
				{
					Path: "/library",
					Meta: map[string]string{
						blazar.RouteMetaTitle: "Library",
						blazar.RouteMetaIcon:  tabler.IconOutlineLibrary,
					},
					Component: func() app.Composer {
						return &LibraryPage{}
					},
				},
			},
		},
	}
}
