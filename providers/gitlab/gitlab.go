package gitlab

import (
	"fmt"
	"net/url"

	"github.com/zquestz/s/providers"
)

func init() {
	providers.AddProvider("gitlab", &Provider{})
}

// Provider merely implements the Provider interface.
type Provider struct{}

// BuildURI generates a search URL for GitLab.
func (p *Provider) BuildURI(q string, _ string) string {
	return fmt.Sprintf("https://gitlab.com/explore/projects/active?name=%s", url.QueryEscape(q))
}

// Tags returns the tags relevant to this provider.
func (p *Provider) Tags(_ string) []string {
	return []string{"code"}
}
