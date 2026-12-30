// Package pagesite tells the host of a page and whether the page belongs to a site. A site is a host with all its
// subdomains. The www form of a host is the same site. The zero Site holds every page.
package pagesite

import (
	"net/url"
	"strings"
)

const (
	webScheme         = "https://"
	worldWideWebLabel = "www."
	labelSeparator    = "."
)

type Site struct{ host string }

func SiteNamed(name string) (Site, bool) {
	address, err := url.Parse(webScheme + name)
	if err != nil || address.Host != name || address.Port() != "" {
		return Site{}, false
	}
	host := comparableHostOf(address)
	return Site{host: host}, host != ""
}

func comparableHostOf(address *url.URL) string {
	host := strings.Trim(strings.ToLower(address.Hostname()), labelSeparator)
	return strings.TrimPrefix(host, worldWideWebLabel)
}

func (s Site) Holds(pageURL string) bool {
	if s.host == "" {
		return true
	}
	host := HostOf(pageURL)
	return host == s.host || strings.HasSuffix(host, labelSeparator+s.host)
}

func HostOf(pageURL string) string {
	address, err := url.Parse(pageURL)
	if err != nil {
		return ""
	}
	return comparableHostOf(address)
}

func (s Site) String() string { return s.host }
