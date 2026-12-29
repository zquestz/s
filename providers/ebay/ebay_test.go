package ebay

import "testing"

func TestBuildURI(t *testing.T) {
	p := Provider{}
	cases := []struct {
		locale, host string
	}{
		{"en_AU", "www.ebay.com.au"},
		{"en_CA", "www.ebay.ca"},
		{"fr_CA", "www.ebay.ca"},
		{"de_DE", "www.ebay.de"},
		{"es_ES", "www.ebay.es"},
		{"fr_FR", "www.ebay.fr"},
		{"en_GB", "www.ebay.co.uk"},
		{"it_IT", "www.ebay.it"},
		{"nl_NL", "www.ebay.nl"},
		{"en_US", "www.ebay.com"},
		{"ja_JP", "www.ebay.com"},
		{"", "www.ebay.com"},
		{"invalid!", "www.ebay.com"},
	}

	for _, c := range cases {
		want := "https://" + c.host + "/sch/i.html?_nkw=B%26O+%2B+%C3%A9%23"
		if got := p.BuildURI("B&O + é#", c.locale); got != want {
			t.Errorf("BuildURI for %q = %q, want %q", c.locale, got, want)
		}
	}
}
