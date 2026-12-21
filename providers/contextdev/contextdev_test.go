package contextdev

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		query, want string
	}{
		{"Go HTTP clients", "https://s.context.dev/?q=Go+HTTP+clients"},
		{"R&D", "https://s.context.dev/?q=R%26D"},
		{"Go #net", "https://s.context.dev/?q=Go+%23net"},
		{"C++", "https://s.context.dev/?q=C%2B%2B"},
		{"café 雪", "https://s.context.dev/?q=caf%C3%A9+%E9%9B%AA"},
	}

	for _, c := range cases {
		if got := p.BuildURI(c.query, ""); got != c.want {
			t.Errorf("BuildURI(%q) = %q, want %q", c.query, got, c.want)
		}
	}
}

func TestTags(t *testing.T) {
	p := Provider{}
	if got := p.Tags(""); len(got) != 0 {
		t.Errorf("Tags() = %v, want no tags", got)
	}
}
