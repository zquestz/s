package unity

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		query, expected string
	}{
		{"shader", "https://unity.com/search#q=shader"},
		{"red shoes", "https://unity.com/search#q=red%20shoes"},
		{"R&D", "https://unity.com/search#q=R%26D"},
		{"C++", "https://unity.com/search#q=C%2B%2B"},
	}

	for _, c := range cases {
		if got := p.BuildURI(c.query, ""); got != c.expected {
			t.Errorf("BuildURI(%q) = %q, want %q", c.query, got, c.expected)
		}
	}
}
