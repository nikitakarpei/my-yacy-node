// Package opensearchdescription serves the OpenSearch description that lets a browser add the
// search page as a search engine.
package opensearchdescription

import (
	"encoding/xml"
	"net/http"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/searchaddress"
)

const Path = "/opensearch.xml"

const (
	contentType          = "application/opensearchdescription+xml"
	searchTermsTemplate  = "{searchTerms}"
	forwardedProtoHeader = "X-Forwarded-Proto"
	secureScheme         = "https"
	plainScheme          = "http"
)

type descriptionWireForm struct {
	XMLName       xml.Name    `xml:"http://a9.com/-/spec/opensearch/1.1/ OpenSearchDescription"`
	ShortName     string      `xml:"ShortName"`
	InputEncoding string      `xml:"InputEncoding"`
	URL           urlWireForm `xml:"Url"`
}

type urlWireForm struct {
	Type     string `xml:"type,attr"`
	Method   string `xml:"method,attr"`
	Template string `xml:"template,attr"`
}

func New() http.Handler {
	return http.HandlerFunc(showDescription)
}

func showDescription(w http.ResponseWriter, r *http.Request) {
	description := descriptionWireForm{
		ShortName:     r.Host,
		InputEncoding: "UTF-8",
		URL: urlWireForm{
			Type:   "text/html",
			Method: http.MethodGet,
			Template: schemeOf(r) + "://" + r.Host + searchaddress.Path + "?" +
				searchaddress.QueryParam + "=" + searchTermsTemplate,
		},
	}
	w.Header().Set("Content-Type", contentType)
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(description)
}

func schemeOf(r *http.Request) string {
	if r.TLS != nil || r.Header.Get(forwardedProtoHeader) == secureScheme {
		return secureScheme
	}
	return plainScheme
}
