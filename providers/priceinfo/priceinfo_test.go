package priceinfo

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		locale, host string
	}{
		{"cs-CZ", "priceinfo.cz"},
		{"en-DE", "de.priceinfo.eu"},
		{"et-EE", "priceinfo.ee"},
		{"es-ES", "priceinfo.es"},
		{"fi-FI", "priceinfo.fi"},
		{"fr-FR", "priceinfo.fr"},
		{"hu-HU", "priceinfo.hu"},
		{"en-IE", "priceinfo.ie"},
		{"lt-LT", "priceinfo.lt"},
		{"lv-LV", "priceinfo.lv"},
		{"pl-PL", "priceinfo.pl"},
		{"ro-RO", "priceinfo.ro"},
		{"sv-SE", "priceinfo.se"},
		{"sl-SI", "priceinfo.si"},
		{"de-AT", "priceinfo.eu"},
		{"", "priceinfo.eu"},
		{"invalid!", "priceinfo.eu"},
	}

	for _, c := range cases {
		want := "https://" + c.host + "/search?q=B%26O+%2B+%C3%A9%23"
		if got := p.BuildURI("B&O + é#", c.locale); got != want {
			t.Errorf("BuildURI for %q = %q, want %q", c.locale, got, want)
		}
	}
}

func TestTags(t *testing.T) {
	p := Provider{}
	if got := p.Tags("en-IE"); len(got) != 0 {
		t.Errorf("Tags() = %v, want no tags", got)
	}
}
