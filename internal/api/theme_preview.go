package api

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// The server renders for at most 45 s on a cold request, so the client must wait longer than that.
const themePreviewTimeout = 60 * time.Second

func (c *Client) ThemePreviewImage(themeID string, width, height int) ([]byte, error) {
	q := url.Values{}
	q.Set("width", strconv.Itoa(width))
	q.Set("height", strconv.Itoa(height))

	hc := *c.HTTPClient
	hc.Timeout = themePreviewTimeout
	status, header, data, err := c.sendWithHeaders(&hc, "GET", "/themes/"+url.PathEscape(themeID)+"/preview_image?"+q.Encode(), nil, "")
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, newImageError(status, header, data)
	}
	if ct := header.Get("Content-Type"); ct != "" && !strings.HasPrefix(ct, "image/png") {
		return nil, fmt.Errorf("expected a PNG from the server, got %s", ct)
	}
	return data, nil
}
