package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// The server waits up to 25 s for the screen, so the client must wait longer than that.
const screenshotTimeout = 40 * time.Second

type Screenshot struct {
	JPEG    []byte
	Width   int
	Height  int
	Size    string
	TakenAt string
}

type ImageError struct {
	Status     int
	Code       string
	Message    string
	RetryAfter string
}

func (e *ImageError) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("API error %d", e.Status)
	}
	return fmt.Sprintf("API error %d: %s", e.Status, e.Message)
}

func (c *Client) Screenshot(screenID, size string) (*Screenshot, error) {
	body, err := json.Marshal(map[string]string{"size": size})
	if err != nil {
		return nil, err
	}

	hc := *c.HTTPClient
	hc.Timeout = screenshotTimeout
	status, header, data, err := c.sendWithHeaders(&hc, "POST", "/screens/"+screenID+"/screenshot", body, "application/json")
	if err != nil {
		return nil, err
	}

	if status >= 400 {
		return nil, newImageError(status, header, data)
	}

	if ct := header.Get("Content-Type"); ct != "" && !isJPEG(ct) {
		return nil, fmt.Errorf("expected a JPEG from the server, got %s", ct)
	}

	width, _ := strconv.Atoi(header.Get("X-Screenshot-Width"))
	height, _ := strconv.Atoi(header.Get("X-Screenshot-Height"))
	return &Screenshot{
		JPEG:    data,
		Width:   width,
		Height:  height,
		Size:    header.Get("X-Screenshot-Size"),
		TakenAt: header.Get("X-Screenshot-Taken-At"),
	}, nil
}

func newImageError(status int, header http.Header, data []byte) *ImageError {
	var payload struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	_ = json.Unmarshal(data, &payload)
	if payload.Error == "" {
		payload.Error = apiErrorMessage(status, data)
	}
	return &ImageError{Status: status, Code: payload.Code, Message: payload.Error, RetryAfter: header.Get("Retry-After")}
}

func isJPEG(contentType string) bool {
	return strings.HasPrefix(contentType, "image/jpeg")
}
