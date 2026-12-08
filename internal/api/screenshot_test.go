package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestScreenshotReturnsPictureAndMetadata(t *testing.T) {
	jpeg := []byte{0xff, 0xd8, 0xff, 0xe0, 0x00}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/api/v1/screens/42/screenshot" {
			t.Errorf("got %s %s", r.Method, r.URL.Path)
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["size"] != "small" {
			t.Errorf("size = %q", body["size"])
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("X-Screenshot-Width", "960")
		w.Header().Set("X-Screenshot-Height", "540")
		w.Header().Set("X-Screenshot-Size", "small")
		w.Header().Set("X-Screenshot-Taken-At", "2026-12-07T10:15:30Z")
		_, _ = w.Write(jpeg)
	}))
	defer server.Close()

	shot, err := New(server.URL, "token").Screenshot("42", "small")
	if err != nil {
		t.Fatal(err)
	}
	if string(shot.JPEG) != string(jpeg) || shot.Width != 960 || shot.Height != 540 || shot.Size != "small" || shot.TakenAt != "2026-12-07T10:15:30Z" {
		t.Errorf("got %+v", shot)
	}
}

func TestScreenshotErrorCarriesCodeAndRetryAfter(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "60")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`{"success":false,"error":"The screen could not take the screenshot (too_large)","code":"too_large"}`))
	}))
	defer server.Close()

	_, err := New(server.URL, "token").Screenshot("42", "large")
	var se *ScreenshotError
	if !errors.As(err, &se) {
		t.Fatalf("err = %v, want *ScreenshotError", err)
	}
	if se.Status != 502 || se.Code != "too_large" || se.RetryAfter != "60" || se.Message == "" {
		t.Errorf("got %+v", se)
	}
}
