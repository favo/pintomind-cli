package commands

import (
	"strings"
	"testing"

	"favo/pintomind-cli/internal/api"
)

func TestCheckThemePreviewSize(t *testing.T) {
	if err := checkThemePreviewSize(1920, 1080); err != nil {
		t.Errorf("1920x1080: %v", err)
	}
	if err := checkThemePreviewSize(320, 3840); err != nil {
		t.Errorf("320x3840: %v", err)
	}
	for _, size := range [][2]int{{319, 1080}, {1920, 3841}} {
		if checkThemePreviewSize(size[0], size[1]) == nil {
			t.Errorf("%v accepted", size)
		}
	}
}

func TestDescribeThemePreviewError(t *testing.T) {
	cases := []struct {
		err  api.ImageError
		want string
	}{
		{api.ImageError{Status: 404}, "theme 7 not found"},
		{api.ImageError{Status: 422, Code: "invalid_size", Message: "width and height must be 320 to 3840"}, "invalid size"},
		{api.ImageError{Status: 429, RetryAfter: "30"}, "try again in 30 seconds"},
		{api.ImageError{Status: 503, Code: "unavailable"}, "can't render"},
		{api.ImageError{Status: 502, Code: "download_failed"}, "download_failed"},
		{api.ImageError{Status: 504, Code: "timed_out"}, "took too long"},
	}
	for _, c := range cases {
		got := describeThemePreviewError("7", &c.err).Error()
		if !strings.Contains(got, c.want) {
			t.Errorf("%d %s: %q, want %q", c.err.Status, c.err.Code, got, c.want)
		}
	}
}
