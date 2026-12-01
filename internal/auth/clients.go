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

// Generated per-host IDs that earlier versions stored; the backend took them over as pintomind-cli.
var retiredClientIDs = map[string]bool{
	"tzSgaAM46bAgS2Ej9lCaN8UhyASG74mNoptwAodM05o": true,
}

func ClientID(stored string) string {
	if stored == "" || retiredClientIDs[stored] {
		return DefaultClientID
	}
	return stored
}
