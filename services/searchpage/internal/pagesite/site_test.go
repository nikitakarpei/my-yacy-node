package pagesite_test

import (
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/pagesite"
)

func TestASiteHoldsThePagesOfItsHostAndSubdomains(t *testing.T) {
	for _, name := range []string{"example.com", "www.example.com", "Example.COM", ".example.com."} {
		site, named := pagesite.SiteNamed(name)
		if !named || site.String() != "example.com" {
			t.Errorf("%q names the site %q, want example.com", name, site)
		}
		for pageURL, want := range map[string]bool{
			"https://example.com/":           true,
			"http://www.example.com/page":    true,
			"https://Docs.Example.com:8443/": true,
			"https://notexample.com/":        false,
			"https://example.com.evil.org/":  false,
			"https://other.org/example.com":  false,
			"https://exa mple.com/":          false,
		} {
			if held := site.Holds(pageURL); held != want {
				t.Errorf("site %q holds %s: %t, want %t", name, pageURL, held, want)
			}
		}
	}
}

func TestHostOfNamesTheHostWithoutItsWWWForm(t *testing.T) {
	for pageURL, want := range map[string]string{
		"https://WWW.Example.com:8443/page": "example.com",
		"https://docs.example.com/":         "docs.example.com",
		"https://exa mple.com/":             "",
	} {
		if host := pagesite.HostOf(pageURL); host != want {
			t.Errorf("host of %s = %q, want %q", pageURL, host, want)
		}
	}
}

func TestTheZeroSiteHoldsEveryPage(t *testing.T) {
	if !(pagesite.Site{}).Holds("https://example.com/") {
		t.Error("the zero site does not hold the page")
	}
}

func TestATextThatIsNotAHostNamesNoSite(t *testing.T) {
	for _, name := range []string{
		"", ".", "example.com/page", "https://example.com", "example.com:80", "a%zz",
	} {
		if site, named := pagesite.SiteNamed(name); named {
			t.Errorf("%q names the site %q, want none", name, site)
		}
	}
}
