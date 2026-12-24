package priceinfo

import (
	"net/url"
	"strings"

	"github.com/zquestz/s/providers"
)

func init() {
	providers.AddProvider("priceinfo", &Provider{})
}

// Provider searches PriceInfo's European product listings.
type Provider struct{}

// BuildURI selects a local market when available, otherwise the EU-wide search.
func (p *Provider) BuildURI(q string, locale string) string {
	host := "priceinfo.eu"
	switch region := providers.Region(locale); region {
	case "DE":
		host = "de.priceinfo.eu"
	case "CZ", "EE", "ES", "FI", "FR", "HU", "IE", "LT", "LV", "PL", "RO", "SE", "SI":
		host = "priceinfo." + strings.ToLower(region)
	}
	return "https://" + host + "/search?q=" + url.QueryEscape(q)
}

// Tags keeps PriceInfo opt-in even when searching the shopping tag.
func (p *Provider) Tags(_ string) []string {
	return nil
}
