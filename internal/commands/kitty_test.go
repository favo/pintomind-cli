package commands

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"regexp"
	"strings"
	"testing"
)

func TestKittyGraphicsSupported(t *testing.T) {
	cases := []struct {
		env  map[string]string
		want bool
	}{
		{map[string]string{"TERM_PROGRAM": "ghostty", "TERM": "xterm-256color"}, true},
		{map[string]string{"TERM": "xterm-ghostty"}, true},
		{map[string]string{"TERM": "xterm-kitty"}, true},
		{map[string]string{"KITTY_WINDOW_ID": "1"}, true},
		{map[string]string{"TERM_PROGRAM": "WezTerm"}, true},
		{map[string]string{"TERM_PROGRAM": "Apple_Terminal"}, false},
		{map[string]string{"TERM": "xterm-256color"}, false},
		{map[string]string{"TERM_PROGRAM": "ghostty", "TMUX": "/tmp/tmux-1000/default,1,0"}, false},
		{map[string]string{"TERM": "screen-256color", "KITTY_WINDOW_ID": "1"}, false},
	}
	for _, c := range cases {
		if got := kittyGraphicsSupported(func(k string) string { return c.env[k] }); got != c.want {
			t.Errorf("%v: got %v, want %v", c.env, got, c.want)
		}
	}
}

func TestFitCells(t *testing.T) {
	term := terminalSize{Cols: 100, Rows: 50, PixelsW: 1000, PixelsH: 1000}
	cases := []struct {
		name       string
		w, h       int
		cols, rows int
	}{
		{"fits", 500, 400, 0, 0},
		{"too wide", 2000, 400, 100, 10},
		{"too tall", 500, 1960, 25, 49},
	}
	for _, c := range cases {
		cols, rows := fitCells(image.Rect(0, 0, c.w, c.h), term)
		if cols != c.cols || rows != c.rows {
			t.Errorf("%s: got %dx%d cells, want %dx%d", c.name, cols, rows, c.cols, c.rows)
		}
	}
	if cols, rows := fitCells(image.Rect(0, 0, 2000, 400), terminalSize{Cols: 80, Rows: 24}); cols != 80 || rows != 0 {
		t.Errorf("without pixel size: got %dx%d, want full width", cols, rows)
	}
	if cols, rows := fitCells(image.Rect(0, 0, 2000, 400), terminalSize{}); cols != 0 || rows != 0 {
		t.Errorf("without a terminal: got %dx%d", cols, rows)
	}
}

func TestShowJPEGInTerminal(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 300, 200))
	for x := range 300 {
		for y := range 200 {
			img.Set(x, y, color.RGBA{uint8(x), uint8(y), uint8(x ^ y), 255})
		}
	}
	var jpg bytes.Buffer
	if err := jpeg.Encode(&jpg, img, nil); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := showJPEGInTerminal(&out, jpg.Bytes(), terminalSize{Cols: 10, Rows: 5}); err != nil {
		t.Fatal(err)
	}

	chunks := regexp.MustCompile("\x1b_G([^;]*);([^\x1b]*)\x1b\\\\").FindAllStringSubmatch(out.String(), -1)
	if len(chunks) < 2 {
		t.Fatalf("want the picture split over several chunks, got %d", len(chunks))
	}
	if chunks[0][1] != "a=T,f=100,q=2,c=10,m=1" {
		t.Errorf("first control data: %q", chunks[0][1])
	}
	var data strings.Builder
	for i, c := range chunks {
		want := "m=1"
		if i == len(chunks)-1 {
			want = "m=0"
		}
		if i > 0 && c[1] != want {
			t.Errorf("chunk %d control data: %q, want %q", i, c[1], want)
		}
		if len(c[2]) > kittyChunkSize {
			t.Errorf("chunk %d is %d bytes", i, len(c[2]))
		}
		data.WriteString(c[2])
	}
	raw, err := base64.StdEncoding.DecodeString(data.String())
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("payload is not a PNG: %v", err)
	}
	if decoded.Bounds().Dx() != 300 || decoded.Bounds().Dy() != 200 {
		t.Errorf("PNG is %v", decoded.Bounds())
	}
	if !strings.HasSuffix(out.String(), "\x1b\\\n") {
		t.Error("want a newline after the picture")
	}

	if err := showJPEGInTerminal(&out, []byte("not a jpeg"), terminalSize{}); err == nil {
		t.Error("want an error for a broken picture")
	}
}
