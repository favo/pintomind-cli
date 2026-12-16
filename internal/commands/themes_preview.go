package commands

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"favo/pintomind-cli/internal/api"
)

const (
	themePreviewMinSize = 320
	themePreviewMaxSize = 3840
)

type themePreviewInfo struct {
	Path   string `json:"path"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	Bytes  int    `json:"bytes"`
}

func newThemesPreviewImageCmd() *cobra.Command {
	var width, height int
	var out string
	var show bool

	cmd := &cobra.Command{
		Use:   "preview-image <theme-id>",
		Short: "Save a PNG picture of the theme, as preview-url shows it",
		Long: "Renders the theme's preview page as a PNG. --width and --height are 320–3840 pixels (default 1920x1080).\n\n" +
			"The first request for a look waits while it is rendered (a few seconds, at most 45); after that it comes\n" +
			"back at once until the theme, its palette or fonts change. At most 20 pictures a minute.\n\n" +
			"Without --out the picture is saved as theme-<id>-<width>x<height>.png in the current directory.\n\n" +
			"--show draws the picture in the terminal instead (kitty graphics protocol: kitty, Ghostty, WezTerm), saving it\n" +
			"only when --out is given too. Where the terminal can't draw it, the picture is saved as usual.",
		Example: "  pintomind themes preview-image 12\n" +
			"  pintomind themes preview-image 12 --width 1080 --height 1920 --out portrait.png\n" +
			"  pintomind themes preview-image 12 --show\n" +
			"  pintomind themes preview-image 12 --out - | imv -",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := checkThemePreviewSize(width, height); err != nil {
				return err
			}
			toStdout := out == "-"
			if toStdout && app(cmd).JSONOutput {
				return errors.New("--json prints to stdout, so it can't be used with --out -")
			}
			if show && app(cmd).JSONOutput {
				return errors.New("--show draws on the terminal, so it can't be used with --json")
			}
			if show && toStdout {
				return errors.New("--show draws on the terminal, so it can't be used with --out -")
			}
			if toStdout && stdoutIsTerminal() {
				return errors.New("refusing to write a PNG to the terminal: redirect stdout or pass --out <file>")
			}

			cmd.SilenceUsage = true
			cmd.SilenceErrors = true

			pngData, err := app(cmd).Client.ThemePreviewImage(args[0], width, height)
			if err != nil {
				return themePreviewError(args[0], err)
			}

			if toStdout {
				_, err := os.Stdout.Write(pngData)
				return err
			}

			if show {
				if stdoutIsTerminal() && kittyGraphicsSupported(os.Getenv) {
					if err := showPNGInTerminal(os.Stdout, pngData, stdoutTerminalSize()); err != nil {
						return err
					}
					if out == "" {
						return nil
					}
				} else {
					fmt.Fprintln(os.Stderr, "This terminal can't draw images (needs kitty, Ghostty or WezTerm); saving the picture instead.")
				}
			}

			path := out
			if path == "" {
				path = fmt.Sprintf("theme-%s-%dx%d.png", args[0], width, height)
			}
			if err := os.WriteFile(path, pngData, 0o644); err != nil {
				return err
			}

			info := themePreviewInfo{Path: path, Width: width, Height: height, Bytes: len(pngData)}
			if app(cmd).JSONOutput {
				printJSON(info)
				return nil
			}
			fmt.Printf("%s (%dx%d)\n", info.Path, info.Width, info.Height)
			return nil
		},
	}

	cmd.Flags().IntVar(&width, "width", 1920, "Width in pixels (320–3840)")
	cmd.Flags().IntVar(&height, "height", 1080, "Height in pixels (320–3840)")
	cmd.Flags().BoolVar(&show, "show", false, "Draw the picture in the terminal (kitty graphics protocol)")
	cmd.Flags().StringVarP(&out, "out", "o", "", "Write the PNG to this file (- for stdout)")
	return cmd
}

func checkThemePreviewSize(width, height int) error {
	for _, v := range []int{width, height} {
		if v < themePreviewMinSize || v > themePreviewMaxSize {
			return fmt.Errorf("--width and --height must be %d to %d", themePreviewMinSize, themePreviewMaxSize)
		}
	}
	return nil
}

func themePreviewError(themeID string, err error) error {
	var ie *api.ImageError
	if !errors.As(err, &ie) {
		if isTimeout(err) {
			return fmt.Errorf("theme %s: no picture from the server in time; try again", themeID)
		}
		return err
	}
	return describeThemePreviewError(themeID, ie)
}

func describeThemePreviewError(themeID string, ie *api.ImageError) error {
	switch ie.Status {
	case http.StatusNotFound:
		return fmt.Errorf("theme %s not found (or the server has no preview image API yet)", themeID)
	case http.StatusUnprocessableEntity:
		return fmt.Errorf("invalid size: %s", ie.Message)
	case http.StatusTooManyRequests:
		wait := "a minute"
		if ie.RetryAfter != "" {
			wait = ie.RetryAfter + " seconds"
		}
		return fmt.Errorf("rate limited: at most 20 theme pictures a minute; try again in %s", wait)
	case http.StatusServiceUnavailable:
		return errors.New("the server can't render theme pictures right now (rendering is not set up or not reachable)")
	case http.StatusBadGateway:
		return fmt.Errorf("the picture of theme %s could not be rendered (%s)", themeID, strings.TrimSpace(firstNonEmpty(ie.Code, ie.Message)))
	case http.StatusGatewayTimeout:
		return fmt.Errorf("rendering theme %s took too long; try again", themeID)
	}
	return ie
}
