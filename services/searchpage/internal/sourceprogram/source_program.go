// Package sourceprogram turns a source plugin that is written in Go into the commands of the source
// contract.
package sourceprogram

import (
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincommands"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincontract"
	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/sourcecontract"
)

type SourcePlugin interface {
	ConfigurationFailureOf(configuration sourcecontract.Configuration) string
	RequestsFor(progress sourcecontract.SearchProgress) []sourcecontract.Request
	FindingsFrom(progress sourcecontract.SearchProgress) sourcecontract.Findings
}

func CommandsOf(plugin SourcePlugin) map[string]plugincommands.Command {
	return map[string]plugincommands.Command{
		plugincontract.DescribeCommand: plugincommands.CommandFrom(
			func(struct{}) plugincontract.Description {
				return plugincontract.Description{
					Kind:            sourcecontract.Kind,
					ContractVersion: sourcecontract.Version,
				}
			},
		),
		plugincontract.CheckConfigurationCommand: plugincommands.CommandFrom(
			func(configuration sourcecontract.Configuration) plugincontract.ConfigurationVerdict {
				return plugincontract.ConfigurationVerdict{
					Failure: plugin.ConfigurationFailureOf(configuration),
				}
			},
		),
		sourcecontract.PlanRequestsCommand: plugincommands.CommandFrom(
			func(progress sourcecontract.SearchProgress) sourcecontract.RequestPlan {
				return sourcecontract.RequestPlan{Requests: plugin.RequestsFor(progress)}
			},
		),
		sourcecontract.ReadAnswersCommand: plugincommands.CommandFrom(plugin.FindingsFrom),
	}
}
