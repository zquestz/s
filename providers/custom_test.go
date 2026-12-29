package providers

import "testing"

var (
	validName     = "example"
	validURL      = "http://example.com/%s"
	validParamURL = "http://example.com/?q=%s"
	encodedURL    = "http://example.com/a%20b/%s"
)

// TestValid checks validation errors on custom providers.
func TestValid(t *testing.T) {
	cases := []struct {
		name  string
		url   string
		valid bool
	}{
		{validName, validURL, true},
		{validName, validParamURL, true},
		{validName, encodedURL, true},
		{"_", validURL, true},
		{"_", validParamURL, true},
		{"-", validURL, false},
		{"-", validParamURL, false},
		{"", validURL, false},
		{"", validParamURL, false},
		{"with whitespace", validURL, false},
		{"with whitespace", validParamURL, false},
		{validName, "noscheme.com?q=%s", false},
		{validName, "http://notoken.com", false},
		{validName, "invalid uri", false},
	}

	for _, c := range cases {
		p := CustomProvider{
			Name: c.name,
			URL:  c.url,
		}

		err := p.Valid()
		if c.valid {
			if err != nil {
				t.Errorf("Provider %#v should be valid but returned error: %s", p, err)
			}
		} else {
			if err == nil {
				t.Errorf("Provider %#v should be invalid but didn't return an error.", p)
			}
		}
	}
}

// TestBuildURI checks that only the query token is replaced in custom URLs.
func TestBuildURI(t *testing.T) {
	cases := []struct {
		url      string
		query    string
		expected string
	}{
		{validURL, "golang", "http://example.com/golang"},
		{validParamURL, "50% off", "http://example.com/?q=50%25+off"},
		{encodedURL, "golang", "http://example.com/a%20b/golang"},
		{"http://example.com/?q=site%3Ago.dev+%s", "golang", "http://example.com/?q=site%3Ago.dev+golang"},
		{"http://example.com/?q=go%20%s", "a b", "http://example.com/?q=go%20a+b"},
		{"http://example.com/?q=%s%20go", "golang", "http://example.com/?q=golang%20go"},
		{"http://example.com/?q=go%%20%s", "golang", "http://example.com/?q=go%20golang"},
	}

	for _, c := range cases {
		p := CustomProvider{
			Name: validName,
			URL:  c.url,
		}

		if got := p.BuildURI(c.query, ""); got != c.expected {
			t.Errorf("BuildURI(%q) with URL %q = %q, want %q", c.query, c.url, got, c.expected)
		}
	}
}
