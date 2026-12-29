package unsplash

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		query, locale, expected string
	}{
		{"red shoes", "", "https://unsplash.com/s/photos/red%20shoes"},
		{"red shoes", "en_US", "https://unsplash.com/s/photos/red%20shoes"},
		{"red shoes", "de_DE", "https://unsplash.com/de/s/fotos/red%20shoes"},
		{"red shoes", "ja_JP", "https://unsplash.com/ja/s/写真/red%20shoes"},
		{"red shoes", "pt_BR", "https://unsplash.com/pt-br/s/fotografias/red%20shoes"},
		{"red shoes", "pt_PT", "https://unsplash.com/pt-br/s/fotografias/red%20shoes"},
		{"50% off", "en_US", "https://unsplash.com/s/photos/50%25%20off"},
	}

	for _, c := range cases {
		if got := p.BuildURI(c.query, c.locale); got != c.expected {
			t.Errorf("BuildURI(%q, %q) = %q, want %q", c.query, c.locale, got, c.expected)
		}
	}
}
