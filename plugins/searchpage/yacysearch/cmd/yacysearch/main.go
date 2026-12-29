// Command yacysearch is the source plugin that searches the YaCy network.
package main

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourceprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/yacysearch"
)

func main() {
	sourceprogram.Run(yacysearch.YaCySearch{})
}
