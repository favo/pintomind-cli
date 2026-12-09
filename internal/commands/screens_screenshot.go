package commands

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"

	"favo/pintomind-cli/internal/api"
)

var screenshotSizes = []string{"small", "medium", "large"}

var stdoutIsTerminal = func() bool {
	return isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())
}

type screenshotInfo struct {
	Path    string `json:"path"`
	Width   int    `json:"width"`
	Height  int    `json:"height"`
	Size    string `json:"size"`
	TakenAt string `json:"taken_at"`
	Bytes   int    `json:"bytes"`
}

func newScreensScreenshotCmd() *cobra.Command {
	var size, out string
	var show bool

	cmd := &cobra.Command{
		Use:   "screenshot <screen-id>",
		Short: "Take a screenshot of what a screen shows right now",
		Long: "Takes a picture of what the screen shows right now, videos and rotation included, and saves it as a JPEG.\n\n" +
			"Only screens whose player supports screenshots can take them (Raspberry Pi and Samsung Tizen players, once\n" +
			"updated); other screens give the screenshot_unsupported error. The screen must be online. Needs the\n" +
			"screens:screenshot scope: an OAuth login made before the server offered it must log in again, and an API\n" +
			"key must have it ticked (new keys don't). The screen gets up to 25 seconds to answer; at most 12\n" +
			"screenshots a minute.\n\n" +
			"Without --out the picture is saved as screen-<id>-<timestamp>.jpg in the current directory.\n\n" +
			"--show draws the picture in the terminal instead (kitty graphics protocol: kitty, Ghostty, WezTerm), saving it\n" +
			"only when --out is given too. Where the terminal can't draw it, the picture is saved as usual.",
		Example: "  pintomind screens screenshot 42\n" +
			"  pintomind screens screenshot 42 --size large --out lobby.jpg\n" +
			"  pintomind screens screenshot 42 --show\n" +
			"  pintomind screens screenshot 42 --out - | imv -\n" +
			"  pintomind screens screenshot 42 --json",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !validScreenshotSize(size) {
				return fmt.Errorf("--size must be %s", strings.Join(screenshotSizes, ", "))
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
				return errors.New("refusing to write a JPEG to the terminal: redirect stdout or pass --out <file>")
			}

			cmd.SilenceUsage = true
			cmd.SilenceErrors = true

			shot, err := app(cmd).Client.Screenshot(args[0], size)
			if err != nil {
				return screenshotError(cmd, args[0], err)
			}

			if toStdout {
				_, err := os.Stdout.Write(shot.JPEG)
				return err
			}

			if show {
				if stdoutIsTerminal() && kittyGraphicsSupported(os.Getenv) {
					if err := showJPEGInTerminal(os.Stdout, shot.JPEG, stdoutTerminalSize()); err != nil {
						return err
					}
					if out == "" {
						return nil
					}
				} else {
					fmt.Fprintln(os.Stderr, "This terminal can't draw images (needs kitty, Ghostty or WezTerm); saving the screenshot instead.")
				}
			}

			path := out
			if path == "" {
				path = screenshotFilename(args[0], shot.TakenAt, time.Now())
			}
			if err := os.WriteFile(path, shot.JPEG, 0o644); err != nil {
				return err
			}

			info := screenshotInfo{Path: path, Width: shot.Width, Height: shot.Height, Size: shot.Size, TakenAt: shot.TakenAt, Bytes: len(shot.JPEG)}
			if app(cmd).JSONOutput {
				printJSON(info)
				return nil
			}
			printScreenshotInfo(os.Stdout, info)
			return nil
		},
	}

	cmd.Flags().StringVar(&size, "size", "medium", "Picture size: small, medium or large")
	cmd.Flags().BoolVar(&show, "show", false, "Draw the picture in the terminal (kitty graphics protocol)")
	cmd.Flags().StringVarP(&out, "out", "o", "", "Write the JPEG to this file (- for stdout)")
	_ = cmd.RegisterFlagCompletionFunc("size", cobra.FixedCompletions(screenshotSizes, cobra.ShellCompDirectiveNoFileComp))
	return cmd
}

func validScreenshotSize(size string) bool {
	for _, s := range screenshotSizes {
		if s == size {
			return true
		}
	}
	return false
}

func screenshotFilename(screenID, takenAt string, now time.Time) string {
	at := now
	if t, err := time.Parse(time.RFC3339, takenAt); err == nil {
		at = t
	}
	return fmt.Sprintf("screen-%s-%s.jpg", screenID, at.Local().Format("20060102-150405"))
}

func printScreenshotInfo(w io.Writer, info screenshotInfo) {
	if info.Width > 0 && info.Height > 0 {
		fmt.Fprintf(w, "%s (%dx%d)\n", info.Path, info.Width, info.Height)
		return
	}
	fmt.Fprintln(w, info.Path)
}

func screenshotError(cmd *cobra.Command, screenID string, err error) error {
	var se *api.ScreenshotError
	if !errors.As(err, &se) {
		if isTimeout(err) {
			return fmt.Errorf("screen %s: no answer from the server in time; try again", screenID)
		}
		return err
	}
	return describeScreenshotError(screenID, se, activeIsOAuth(cmd))
}

func describeScreenshotError(screenID string, se *api.ScreenshotError, oauth bool) error {
	switch se.Status {
	case http.StatusNotFound:
		if se.Code == "screenshot_unsupported" {
			return fmt.Errorf("screen %s can't take screenshots: its player doesn't support screenshots. Raspberry Pi and Samsung Tizen players do once updated: update the player and let it reconnect", screenID)
		}
		return fmt.Errorf("screen %s not found (or the server has no screenshot API yet)", screenID)
	case http.StatusForbidden:
		if strings.Contains(se.Message, "scope 'screens'") {
			if oauth {
				return errors.New("your login has no screens:screenshot scope; it was made before the server offered it. Run 'pintomind login' again")
			}
			return errors.New("the API key has no screens:screenshot scope; tick it on the key in the web app (new keys don't get it)")
		}
		return fmt.Errorf("no access to take screenshots on screen %s: %s", screenID, se.Message)
	case http.StatusConflict:
		return fmt.Errorf("screen %s is offline; it must be online to take a screenshot (pintomind screens wait-online %s)", screenID, screenID)
	case http.StatusUnprocessableEntity:
		return fmt.Errorf("invalid size: %s", se.Message)
	case http.StatusTooManyRequests:
		wait := "a minute"
		if se.RetryAfter != "" {
			wait = se.RetryAfter + " seconds"
		}
		return fmt.Errorf("rate limited: at most 12 screenshots a minute; try again in %s", wait)
	case http.StatusBadGateway:
		switch se.Code {
		case "screen_unavailable":
			return fmt.Errorf("screen %s is not reachable right now; try again", screenID)
		case "capture_failed":
			return fmt.Errorf("screen %s failed to take the picture; try again", screenID)
		case "too_large":
			return fmt.Errorf("the picture from screen %s was too large to send; try --size small", screenID)
		case "invalid_picture":
			return fmt.Errorf("screen %s sent a picture that could not be read; try again", screenID)
		}
		return fmt.Errorf("screen %s could not take the screenshot (%s)", screenID, se.Message)
	case http.StatusGatewayTimeout:
		return fmt.Errorf("screen %s did not answer within 25 seconds; try again", screenID)
	}
	return se
}

func isTimeout(err error) bool {
	var t interface{ Timeout() bool }
	return errors.As(err, &t) && t.Timeout()
}
