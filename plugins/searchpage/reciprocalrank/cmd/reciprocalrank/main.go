// Command reciprocalrank is the ordering plugin that scores results by reciprocal rank fusion.
package main

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/orderingprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/reciprocalrank"
)

func main() {
	orderingprogram.Run(reciprocalrank.ReciprocalRank{})
}
