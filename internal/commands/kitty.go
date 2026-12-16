package commands

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"strings"

	"golang.org/x/sys/unix"
)

const kittyChunkSize = 4096

type terminalSize struct {
	Cols, Rows       int
	PixelsW, PixelsH int
}

var stdoutTerminalSize = func() terminalSize {
	ws, err := unix.IoctlGetWinsize(int(os.Stdout.Fd()), unix.TIOCGWINSZ)
	if err != nil {
		return terminalSize{}
	}
	return terminalSize{Cols: int(ws.Col), Rows: int(ws.Row), PixelsW: int(ws.Xpixel), PixelsH: int(ws.Ypixel)}
}

func kittyGraphicsSupported(getenv func(string) string) bool {
	if getenv("TMUX") != "" || strings.HasPrefix(getenv("TERM"), "screen") {
		return false
	}
	if getenv("KITTY_WINDOW_ID") != "" || strings.Contains(getenv("TERM"), "kitty") {
		return true
	}
	switch strings.ToLower(getenv("TERM_PROGRAM")) {
	case "ghostty", "wezterm":
		return true
	}
	return getenv("TERM") == "xterm-ghostty"
}

func showJPEGInTerminal(w io.Writer, jpegData []byte, term terminalSize) error {
	img, err := jpeg.Decode(bytes.NewReader(jpegData))
	if err != nil {
		return fmt.Errorf("could not read the screenshot: %w", err)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return err
	}
	cols, rows := fitCells(img.Bounds(), term)
	return writeKittyImage(w, buf.Bytes(), cols, rows)
}

func showPNGInTerminal(w io.Writer, pngData []byte, term terminalSize) error {
	cfg, err := png.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		return fmt.Errorf("could not read the picture: %w", err)
	}
	cols, rows := fitCells(image.Rect(0, 0, cfg.Width, cfg.Height), term)
	return writeKittyImage(w, pngData, cols, rows)
}

// fitCells returns the cell box to scale the image into, or zeros to draw it at its own size.
func fitCells(bounds image.Rectangle, term terminalSize) (cols, rows int) {
	if term.Cols <= 0 {
		return 0, 0
	}
	if term.PixelsW <= 0 || term.PixelsH <= 0 || term.Rows <= 1 {
		return term.Cols, 0
	}
	cellW := float64(term.PixelsW) / float64(term.Cols)
	cellH := float64(term.PixelsH) / float64(term.Rows)
	w := float64(bounds.Dx()) / cellW
	h := float64(bounds.Dy()) / cellH
	scale := min(1, float64(term.Cols)/w, float64(term.Rows-1)/h)
	if scale >= 1 {
		return 0, 0
	}
	return max(1, int(w*scale)), max(1, int(h*scale))
}

func writeKittyImage(w io.Writer, pngData []byte, cols, rows int) error {
	encoded := base64.StdEncoding.EncodeToString(pngData)
	control := "a=T,f=100,q=2"
	if cols > 0 {
		control += fmt.Sprintf(",c=%d", cols)
	}
	if rows > 0 {
		control += fmt.Sprintf(",r=%d", rows)
	}
	for first := true; first || encoded != ""; first = false {
		chunk := encoded[:min(kittyChunkSize, len(encoded))]
		encoded = encoded[len(chunk):]
		more := 0
		if encoded != "" {
			more = 1
		}
		prefix := fmt.Sprintf("m=%d", more)
		if first {
			prefix = control + "," + prefix
		}
		if _, err := fmt.Fprintf(w, "\x1b_G%s;%s\x1b\\", prefix, chunk); err != nil {
			return err
		}
	}
	_, err := fmt.Fprintln(w)
	return err
}
