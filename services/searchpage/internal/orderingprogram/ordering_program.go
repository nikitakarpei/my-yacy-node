// Package orderingprogram turns an ordering plugin that is written in Go into the commands of the
// ordering contract.
package orderingprogram

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/orderingcontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincontract"
)

type OrderingPlugin interface {
	ConfigurationFailureOf(configuration orderingcontract.Configuration) string
	OrderOf(searchResults orderingcontract.SearchResults) []int
}

func CommandsOf(plugin OrderingPlugin) map[string]plugincommands.Command {
	return map[string]plugincommands.Command{
		plugincontract.DescribeCommand: plugincommands.CommandFrom(
			func(struct{}) plugincontract.Description {
				return plugincontract.Description{
					Kind:            orderingcontract.Kind,
					ContractVersion: orderingcontract.Version,
				}
			},
		),
		plugincontract.CheckConfigurationCommand: plugincommands.CommandFrom(
			func(configuration orderingcontract.Configuration) plugincontract.ConfigurationVerdict {
				return plugincontract.ConfigurationVerdict{
					Failure: plugin.ConfigurationFailureOf(configuration),
				}
			},
		),
		orderingcontract.OrderResultsCommand: plugincommands.CommandFrom(
			func(searchResults orderingcontract.SearchResults) orderingcontract.ResultOrder {
				return orderingcontract.ResultOrder{Order: plugin.OrderOf(searchResults)}
			},
		),
	}
}
