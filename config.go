package config

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

var ErrNotFound = errors.New("config missing")
var ErrEmpty = errors.New("empty mode")

type BadMode string

func (m BadMode) Error() string {
	return fmt.Sprintf("unknown mode %q", string(m))
}

func Validate(src fs.FS) error {
	data, err := fs.ReadFile(src, "mode.cfg")
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("mode.cfg: %w", ErrNotFound)
	}
	if err != nil {
		return fmt.Errorf("read config: %w", err)
	}
	mode := strings.Trim(string(data), " \t\r\n")
	switch mode {
	case "dev", "test", "prod":
		return nil
	case "":
		return fmt.Errorf("mode.cfg: %w", ErrEmpty)
	default:
		return fmt.Errorf("mode.cfg: %w", BadMode(mode))
	}
}

func Advice(err error) string {
	var bad BadMode
	switch {
	case err == nil:
		return "Ready"
	case errors.Is(err, ErrNotFound):
		return "Create mode.cfg"
	case errors.Is(err, ErrEmpty):
		return "Enter a mode"
	case errors.As(err, &bad):
		return fmt.Sprintf("Replace %q", string(bad))
	default:
		return err.Error()
	}
}
