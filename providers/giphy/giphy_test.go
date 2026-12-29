package giphy

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		query, expected string
	}{
		{"shoes", "https://giphy.com/search/shoes"},
		{"red shoes", "https://giphy.com/search/red%20shoes"},
		{"50% off", "https://giphy.com/search/50%25%20off"},
		{"AC/DC", "https://giphy.com/search/AC%2FDC"},
	}

	for _, c := range cases {
		if got := p.BuildURI(c.query, ""); got != c.expected {
			t.Errorf("BuildURI(%q) = %q, want %q", c.query, got, c.expected)
		}
	}
}
