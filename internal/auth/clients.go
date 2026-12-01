package auth

import (
	"net/url"
	"strings"
)

// Fixed in the backend's config/oauth_clients.yml (uid: pintomind-cli), the same on every host.
const DefaultClientID = "pintomind-cli"

func Host(baseURL string) string {
	u, err := url.Parse(NormalizeBaseURL(baseURL))
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}
