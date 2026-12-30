package demo

import (
	"github.com/tekkamanendless/simpledj"
)

type LibraryModel struct {
	Songs []simpledj.LibraryEntry
}

var libraryModel = &LibraryModel{}
