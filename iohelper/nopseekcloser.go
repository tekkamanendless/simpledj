package iohelper

import "io"

func NopSeekCloser(seeker io.ReadSeeker) io.ReadSeekCloser {
	return &nopSeekCloser{
		seeker: seeker,
	}
}

type nopSeekCloser struct {
	seeker io.ReadSeeker
}

var _ io.ReadSeekCloser = (*nopSeekCloser)(nil)

func (n *nopSeekCloser) Read(p []byte) (int, error) {
	return n.seeker.Read(p)
}

func (n *nopSeekCloser) Seek(offset int64, whence int) (int64, error) {
	return n.seeker.Seek(offset, whence)
}

func (n *nopSeekCloser) Close() error {
	return nil
}
