// Command brave is the source plugin that searches the web through the Brave Search API.
package main

import (
	"fmt"
	"os"

	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/sourceprogram"
	"github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/brave"
)

func main() {
	if err := plugincommands.Run(
		sourceprogram.CommandsOf(brave.BraveSearch{}), os.Args[1:], os.Stdin, os.Stdout,
	); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
