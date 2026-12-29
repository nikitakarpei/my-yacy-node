// Package plugincontract holds the vocabulary that every kind of searchpage plugin shares: the
// commands that searchpage runs at start and the documents that they give.
package plugincontract

const (
	DescribeCommand           = "describe"
	CheckConfigurationCommand = "check_configuration"
)

type Description struct {
	Kind            string `json:"kind"`
	ContractVersion int    `json:"contract_version"`
}

type ConfigurationVerdict struct {
	Failure string `json:"failure,omitempty"`
}
