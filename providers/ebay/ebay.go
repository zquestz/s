package ebay

import (
	"fmt"
	"net/url"

	"github.com/zquestz/s/providers"
)

func init() {
	providers.AddProvider("ebay", &Provider{})
}

// Provider merely implements the Provider interface.
type Provider struct{}

// BuildURI generates a search URL for eBay.
func (p *Provider) BuildURI(q string, locale string) string {
	switch providers.Region(locale) {
	case "AU":
		return fmt.Sprintf("https://www.ebay.com.au/sch/i.html?_nkw=%s", url.QueryEscape(q))
	case "CA":
		return fmt.Sprintf("https://www.ebay.ca/sch/i.html?_nkw=%s", url.QueryEscape(q))
	case "DE":
		return fmt.Sprintf("https://www.ebay.de/sch/i.html?_nkw=%s", url.QueryEscape(q))
	case "ES":
		return fmt.Sprintf("https://www.ebay.es/sch/i.html?_nkw=%s", url.QueryEscape(q))
	case "FR":
		return fmt.Sprintf("https://www.ebay.fr/sch/i.html?_nkw=%s", url.QueryEscape(q))
	case "GB":
		return fmt.Sprintf("https://www.ebay.co.uk/sch/i.html?_nkw=%s", url.QueryEscape(q))
	case "IT":
		return fmt.Sprintf("https://www.ebay.it/sch/i.html?_nkw=%s", url.QueryEscape(q))
	case "NL":
		return fmt.Sprintf("https://www.ebay.nl/sch/i.html?_nkw=%s", url.QueryEscape(q))
	default:
		return fmt.Sprintf("https://www.ebay.com/sch/i.html?_nkw=%s", url.QueryEscape(q))
	}
}

// Tags returns the tags relevant to this provider.
func (p *Provider) Tags(_ string) []string {
	return []string{"shopping"}
}
