// Command reciprocalrank is the ordering plugin that scores results by reciprocal rank fusion.
package main

import (
	"fmt"
	"os"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/orderingprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/reciprocalrank"
)

func main() {
	if err := plugincommands.Run(
		orderingprogram.CommandsOf(
			reciprocalrank.ReciprocalRank{},
		),
		os.Args[1:],
		os.Stdin,
		os.Stdout,
	); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
