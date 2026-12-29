// Package pluginacceptance decides at start whether searchpage can use a plugin: the plugin must
// follow a contract that searchpage knows and must accept its configuration.
package pluginacceptance

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/nikitakarpei/yacy-rwi-node/searchpage/internal/plugincontract"
)

var (
	errRunFailed             = errors.New("the plugin did not answer")
	errContractUnknown       = errors.New("searchpage does not know the contract of the plugin")
	errConfigurationRejected = errors.New("the plugin rejects its configuration")
)

type PluginProgram interface {
	Run(ctx context.Context, command string, input any, output any) bool
}

type Contract struct {
	Kind     string
	Versions []int
}

func Accept(
	ctx context.Context,
	program PluginProgram,
	contract Contract,
	configuration any,
) error {
	if err := acceptDescription(ctx, program, contract); err != nil {
		return err
	}
	return acceptConfiguration(ctx, program, configuration)
}

func acceptDescription(ctx context.Context, program PluginProgram, contract Contract) error {
	var description plugincontract.Description
	if !program.Run(ctx, plugincontract.DescribeCommand, struct{}{}, &description) {
		return fmt.Errorf("%w: %s", errRunFailed, plugincontract.DescribeCommand)
	}
	if description.Kind != contract.Kind ||
		!slices.Contains(contract.Versions, description.ContractVersion) {
		return fmt.Errorf("%w: %s %d, want %s %v", errContractUnknown,
			description.Kind, description.ContractVersion, contract.Kind, contract.Versions)
	}
	return nil
}

func acceptConfiguration(ctx context.Context, program PluginProgram, configuration any) error {
	var verdict plugincontract.ConfigurationVerdict
	if !program.Run(ctx, plugincontract.CheckConfigurationCommand, configuration, &verdict) {
		return fmt.Errorf("%w: %s", errRunFailed, plugincontract.CheckConfigurationCommand)
	}
	if verdict.Failure != "" {
		return fmt.Errorf("%w: %s", errConfigurationRejected, verdict.Failure)
	}
	return nil
}
