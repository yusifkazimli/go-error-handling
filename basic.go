package config

import (
	"errors"
	"io/fs"
	"strings"
)

func Basic(src fs.FS) error {
	data, err := fs.ReadFile(src, "mode.cfg")
	if err != nil {
		return err
	}
	mode := strings.Trim(string(data), " \t\r\n")
	switch mode {
	case "dev", "test", "prod":
		return nil
	case "":
		return errors.New("empty mode")
	default:
		return errors.New("unknown mode")
	}
}
