// Command mwmbl is the source plugin that searches the web through the Mwmbl search API.
package main

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourceprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/mwmbl"
)

func main() {
	sourceprogram.Run(mwmbl.MwmblSearch{})
}
