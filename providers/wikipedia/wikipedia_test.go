package wikipedia

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		locale, host string
	}{
		{"ca_ES", "ca.wikipedia.org"},
		{"de_DE", "de.wikipedia.org"},
		{"de_AT", "de.wikipedia.org"},
		{"es_ES", "es.wikipedia.org"},
		{"es_MX", "es.wikipedia.org"},
		{"fr_FR", "fr.wikipedia.org"},
		{"fr_CA", "fr.wikipedia.org"},
		{"it_IT", "it.wikipedia.org"},
		{"ja_JP", "ja.wikipedia.org"},
		{"nl_NL", "nl.wikipedia.org"},
		{"pt_BR", "pt.wikipedia.org"},
		{"pt_PT", "pt.wikipedia.org"},
		{"en_US", "en.wikipedia.org"},
		{"en_CA", "en.wikipedia.org"},
		{"en_DE", "en.wikipedia.org"},
		{"sv_SE", "en.wikipedia.org"},
		{"", "en.wikipedia.org"},
		{"invalid!", "en.wikipedia.org"},
	}

	for _, c := range cases {
		want := "https://" + c.host + "/wiki/Special:Search?search=B%26O+%2B+%C3%A9%23"
		if got := p.BuildURI("B&O + é#", c.locale); got != want {
			t.Errorf("BuildURI for %q = %q, want %q", c.locale, got, want)
		}
	}
}
