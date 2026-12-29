// Package orderingprogram runs an ordering plugin that is written in Go as a program that answers the
// commands of the ordering contract.
package orderingprogram

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/orderingcontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpagecontract/plugincontract"
)

type OrderingPlugin interface {
	ConfigurationFailureOf(configuration orderingcontract.Configuration) string
	OrderOf(mergedResults orderingcontract.MergedResults) []int
}

func Run(plugin OrderingPlugin) {
	plugincommands.RunProcess(CommandsOf(plugin))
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
			func(mergedResults orderingcontract.MergedResults) orderingcontract.ResultOrder {
				return orderingcontract.ResultOrder{Order: plugin.OrderOf(mergedResults)}
			},
		),
	}
}
