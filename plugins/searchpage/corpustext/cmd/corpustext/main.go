// Command corpustext is the source plugin that searches the crawled pages.
package main

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourceprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/corpustext"
)

func main() {
	sourceprogram.Run(corpustext.CorpusText{})
}
