// Command brave is the source plugin that searches the web through the Brave Search API.
package main

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourceprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/brave"
)

func main() {
	sourceprogram.Run(brave.BraveSearch{})
}
