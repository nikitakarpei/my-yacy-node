// Command corpustext is the source plugin that searches the crawled pages.
package main

import (
	"fmt"
	"os"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourceprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/corpustext"
)

func main() {
	if err := plugincommands.Run(
		sourceprogram.CommandsOf(corpustext.CorpusText{}), os.Args[1:], os.Stdin, os.Stdout,
	); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
