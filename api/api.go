package api

type API struct {
	Jukebox APIJukebox `api:"httppath:/jukebox"`
}
