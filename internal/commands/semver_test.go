package commands

import "testing"

func TestNewerVersion(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v1.13.1", "v1.13.0", true},
		{"v1.14.0", "v1.13.9", true},
		{"v2.0.0", "v1.99.99", true},
		{"v1.10.0", "v1.9.0", true},
		{"v1.13.0", "v1.13.1", false},
		{"v1.13.1", "v1.13.1", false},
		{"v1.13.1", "dev", true},
		{"", "v1.13.1", false},
		{"nightly", "v1.13.1", false},
		{"v1.13.1", "1.13.0-dirty", false},
	}
	for _, c := range cases {
		if got := newerVersion(c.latest, c.current); got != c.want {
			t.Errorf("newerVersion(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestNormalizeVersion(t *testing.T) {
	for in, want := range map[string]string{"v1.13.1": "v1.13.1", "1.13.1": "v1.13.1", "dev": "dev"} {
		if got := normalizeVersion(in); got != want {
			t.Errorf("normalizeVersion(%q) = %q, want %q", in, got, want)
		}
	}
}
