package config

import (
	"errors"
	"io/fs"
)

func dropped(src fs.FS) {
	Validate(src)
}
func overwritten(a, b fs.FS) error {
	err := Validate(a)
	err = Validate(b)
	return err
}
func wrong(err error) bool {
	var bad BadMode
	return errors.As(err, bad)
}
