package coursera

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		query, expected string
	}{
		{"python", "https://www.coursera.org/courses?query=python"},
		{"machine learning", "https://www.coursera.org/courses?query=machine+learning"},
		{"R&D", "https://www.coursera.org/courses?query=R%26D"},
	}

	for _, c := range cases {
		if got := p.BuildURI(c.query, ""); got != c.expected {
			t.Errorf("BuildURI(%q) = %q, want %q", c.query, got, c.expected)
		}
	}
}
