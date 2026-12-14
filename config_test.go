package config

import (
	"errors"
	"io/fs"
	"testing"
	"testing/fstest"
)

func file(s string) fstest.MapFS {
	return fstest.MapFS{"mode.cfg": {Data: []byte(s)}}
}

func TestValidate(t *testing.T) {
	dir := fstest.MapFS{"mode.cfg": {Mode: fs.ModeDir}}
	cases := []struct {
		name    string
		input   fstest.MapFS
		wantErr error
	}{
		{"missing", fstest.MapFS{}, ErrNotFound},
		{"directory", dir, fs.ErrInvalid},
		{"empty", file(" "), ErrEmpty},
		{"unknown", file("qa"), BadMode("qa")},
		{"valid", file("prod\n"), nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := Validate(tc.input)
			if !errors.Is(got, tc.wantErr) {
				t.Fatalf("got %v, want %v", got, tc.wantErr)
			}
		})
	}
}
