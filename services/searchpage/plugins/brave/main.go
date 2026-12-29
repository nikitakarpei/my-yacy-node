// Command brave is the source plugin that searches the web through the Brave Search API.
package main

import (
	"fmt"
	"os"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceplugins/brave"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourceprogram"
)

func main() {
	if err := plugincommands.Run(
		sourceprogram.CommandsOf(brave.BraveSearch{}), os.Args[1:], os.Stdin, os.Stdout,
	); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
