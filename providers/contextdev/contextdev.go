package contextdev

import (
	"net/url"

	"github.com/zquestz/s/providers"
)

func init() {
	providers.AddProvider("contextdev", &Provider{})
}

// Provider uses Context.dev's browser shortcut for interactive search.
type Provider struct{}

// BuildURI builds a Context.dev browser URL for the user's query.
func (p *Provider) BuildURI(q string, _ string) string {
	return "https://s.context.dev/?q=" + url.QueryEscape(q)
}

// Tags returns no tags so selecting a tag alone does not include Context.dev.
func (p *Provider) Tags(_ string) []string {
	return nil
}
