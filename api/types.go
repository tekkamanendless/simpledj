package api

import "time"

type Duration time.Duration

func (d *Duration) ParseString(input string) error {
	duration, err := time.ParseDuration(input)
	if err != nil {
		return err
	}
	*d = Duration(duration)
	return nil
}
