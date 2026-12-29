package ardmediathek

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		query, expected string
	}{
		{"shoes", "https://www.ardmediathek.de/suche/shoes/"},
		{"red shoes", "https://www.ardmediathek.de/suche/red%20shoes/"},
		{"50% off", "https://www.ardmediathek.de/suche/50%25%20off/"},
		{"AC/DC", "https://www.ardmediathek.de/suche/AC%2FDC/"},
	}

	for _, c := range cases {
		if got := p.BuildURI(c.query, ""); got != c.expected {
			t.Errorf("BuildURI(%q) = %q, want %q", c.query, got, c.expected)
		}
	}
}
