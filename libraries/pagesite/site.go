// Package pagesite tells the host of a page and whether the page belongs to a site. A site is a host with all its
// subdomains. The www form of a host is the same site. The zero Site holds every page.
package pagesite

import (
	"net/url"
	"regexp"
	"strings"
)

const (
	worldWideWebLabel = "www."
	labelSeparator    = "."

	urlPatternUpToSubdomains = `https?://([^/?\#]*[.@])?`
	urlPatternAfterHost      = `\.?(:[0-9]+)?([/?\#].*)?`
)

var hostName = regexp.MustCompile(`^[\p{L}\p{N}._-]{1,253}$`)

type Site struct{ host string }

func SiteNamed(name string) (Site, bool) {
	if !hostName.MatchString(name) {
		return Site{}, false
	}
	host := comparableHostFrom(name)
	return Site{host: host}, host != ""
}

func comparableHostFrom(host string) string {
	host = strings.Trim(strings.ToLower(host), labelSeparator)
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
	return comparableHostFrom(address.Hostname())
}

func (s Site) URLPattern() string {
	return urlPatternUpToSubdomains + regexp.QuoteMeta(s.host) + urlPatternAfterHost
}

func (s Site) String() string { return s.host }
