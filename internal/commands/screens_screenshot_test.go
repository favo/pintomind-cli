package commands

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"favo/pintomind-cli/internal/api"
)

func TestScreenshotFilename(t *testing.T) {
	now := time.Date(2026, 12, 7, 9, 0, 0, 0, time.Local)
	taken := time.Date(2026, 12, 7, 10, 15, 30, 0, time.UTC)

	want := "screen-42-" + taken.Local().Format("20060102-150405") + ".jpg"
	if got := screenshotFilename("42", taken.Format(time.RFC3339), now); got != want {
		t.Errorf("from taken_at: got %q, want %q", got, want)
	}
	if got := screenshotFilename("42", "", now); got != "screen-42-20261207-090000.jpg" {
		t.Errorf("without taken_at: got %q", got)
	}
}

func TestValidScreenshotSize(t *testing.T) {
	for _, size := range []string{"small", "medium", "large"} {
		if !validScreenshotSize(size) {
			t.Errorf("%s should be valid", size)
		}
	}
	if validScreenshotSize("huge") {
		t.Error("huge should be invalid")
	}
}

func TestPrintScreenshotInfo(t *testing.T) {
	var buf bytes.Buffer
	printScreenshotInfo(&buf, screenshotInfo{Path: "screen-42.jpg", Width: 1920, Height: 1080})
	if buf.String() != "screen-42.jpg (1920x1080)\n" {
		t.Errorf("got %q", buf.String())
	}
}

func TestDescribeScreenshotError(t *testing.T) {
	scopeMessage := "Missing required permission 'screenshot' for scope 'screens'"
	cases := []struct {
		err   api.ScreenshotError
		oauth bool
		want  string
	}{
		{api.ScreenshotError{Status: 404, Code: "screenshot_unsupported"}, false, "can't take screenshots"},
		{api.ScreenshotError{Status: 404, Message: "Not found"}, false, "screen 42 not found"},
		{api.ScreenshotError{Status: 403, Message: scopeMessage}, true, "Run 'pintomind login' again"},
		{api.ScreenshotError{Status: 403, Message: scopeMessage}, false, "tick it on the key"},
		{api.ScreenshotError{Status: 403, Message: "Your role may not take screenshots on this screen"}, true, "Your role may not"},
		{api.ScreenshotError{Status: 409, Code: "screen_offline"}, false, "is offline"},
		{api.ScreenshotError{Status: 422, Code: "invalid_size", Message: "Unknown size"}, false, "invalid size"},
		{api.ScreenshotError{Status: 429, RetryAfter: "60"}, false, "try again in 60 seconds"},
		{api.ScreenshotError{Status: 502, Code: "screen_unavailable"}, false, "not reachable"},
		{api.ScreenshotError{Status: 502, Code: "capture_failed"}, false, "failed to take the picture"},
		{api.ScreenshotError{Status: 502, Code: "too_large"}, false, "--size small"},
		{api.ScreenshotError{Status: 502, Code: "invalid_picture"}, false, "could not be read"},
		{api.ScreenshotError{Status: 504, Code: "screenshot_timeout"}, false, "within 25 seconds"},
		{api.ScreenshotError{Status: 500, Message: "boom"}, false, "API error 500: boom"},
	}
	for _, c := range cases {
		got := describeScreenshotError("42", &c.err, c.oauth).Error()
		if !strings.Contains(got, c.want) {
			t.Errorf("%d %s: got %q, want it to contain %q", c.err.Status, c.err.Code, got, c.want)
		}
	}
}
