package thepiratebay

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		query, expected string
	}{
		{"shoes", "https://thepiratebay.org/search/shoes"},
		{"red shoes", "https://thepiratebay.org/search/red%20shoes"},
		{"50% off", "https://thepiratebay.org/search/50%25%20off"},
		{"AC/DC", "https://thepiratebay.org/search/AC%2FDC"},
	}

	for _, c := range cases {
		if got := p.BuildURI(c.query, ""); got != c.expected {
			t.Errorf("BuildURI(%q) = %q, want %q", c.query, got, c.expected)
		}
	}
}
