package textsearch

import (
	"errors"
	"fmt"
	"strings"

	"github.com/nikitakarpei/yacy-rwi-node/documentextraction"
	"github.com/nikitakarpei/yacy-rwi-node/pagesite"
)

const (
	DefaultMatchLimit = 10
	MaximumMatchLimit = 50
)

type Search struct {
	Query    string
	Language string
	Site     pagesite.Site
	Offset   int
	Limit    int
}

func SearchFrom(query, language, siteName string, offset, limit int) (Search, error) {
	trimmedQuery := strings.TrimSpace(query)
	if trimmedQuery == "" {
		return Search{}, errors.New("query: must hold a word")
	}
	if offset < 0 {
		return Search{}, fmt.Errorf("offset %d: must not be negative", offset)
	}
	if limit < 1 {
		return Search{}, fmt.Errorf("limit %d: must be positive", limit)
	}
	site, named := pagesite.SiteNamed(siteName)
	if siteName != "" && !named {
		return Search{}, fmt.Errorf("site %q: must be a host name", siteName)
	}
	return Search{
		Query:    trimmedQuery,
		Language: documentextraction.LanguageCodeOf(language),
		Site:     site,
		Offset:   offset,
		Limit:    min(limit, MaximumMatchLimit),
	}, nil
}

func (s Search) HasSite() bool {
	return s.Site != pagesite.Site{}
}
