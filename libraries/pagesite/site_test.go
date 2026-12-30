package pagesite_test

import (
	"regexp"
	"testing"

	"github.com/nikitakarpei/yacy-rwi-node/pagesite"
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
		"", ".", "example.com/page", "https://example.com", "example.com:80", "a%zz", "it's.example", `a"b.example`, "a b",
	} {
		if site, named := pagesite.SiteNamed(name); named {
			t.Errorf("%q names the site %q, want none", name, site)
		}
	}
}

func TestTheURLPatternOfASiteMatchesThePagesThatTheSiteHolds(t *testing.T) {
	site, _ := pagesite.SiteNamed("example.com")
	pattern := regexp.MustCompile("^(" + site.URLPattern() + ")$")
	for _, pageURL := range []string{
		"https://example.com",
		"http://www.example.com/page?a=b#c",
		"https://docs.example.com:8443/",
		"https://user@example.com/",
		"https://example.com./",
		"https://example.com?a=b",
		"https://notexample.com/",
		"https://examplexcom/",
		"https://example.com.evil.org/",
		"https://example.com@evil.org/",
		"https://other.org/?u=https://example.com/",
		"https://other.org/#.example.com/",
	} {
		if matched, held := pattern.MatchString(pageURL), site.Holds(pageURL); matched != held {
			t.Errorf("pattern matches %s: %t, but the site holds it: %t", pageURL, matched, held)
		}
	}
}
