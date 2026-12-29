package pagerwiassembly

import (
	"net/url"

	"github.com/nikitakarpei/yacy-rwi-node/pagerwicontract"
	"github.com/nikitakarpei/yacy-rwi-node/pagescrapecontract"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/envconfig"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/natspermissions"
	"github.com/nikitakarpei/yacy-rwi-node/serviceruntime/serviceconnections"
)

const (
	EnvPageOfferNATSURL           = "SCRAPE_PAGE_OFFER_NATS_URL"
	EnvPageOfferNATSInboxPrefix   = "SCRAPE_PAGE_OFFER_NATS_INBOX_PREFIX"
	EnvPageOfferDurable           = "SCRAPE_PAGE_OFFER_DURABLE"
	EnvPageOfferIntakeConcurrency = "SCRAPE_PAGE_OFFER_INTAKE_CONCURRENCY"
	EnvPageRWINATSURL             = "PAGE_RWI_NATS_URL"
	EnvPageRWINATSInboxPrefix     = "PAGE_RWI_NATS_INBOX_PREFIX"
	EnvPageRWIMaxBytes            = "PAGE_RWI_MAX_BYTES"
	EnvPageRWIPartitionExponent   = "PAGE_RWI_PARTITION_EXPONENT"
	EnvProvisionStreams           = "PAGERWI_PROVISION_STREAMS"
	EnvOpsAddr                    = "PAGERWI_OPS_ADDR"
	EnvConnectionChannel          = "PAGERWI_CONNECTION_CHANNEL"
	EnvStatementSignerURL         = "PAGERWI_STATEMENT_SIGNER_URL"
	EnvBuiltAt                    = "PAGERWI_BUILT_AT"

	DefaultPageOfferDurable           = "pagerwi"
	DefaultPageOfferIntakeConcurrency = 4
	DefaultPageRWIMaxBytes            = "1GB"
	DefaultPageRWIPartitionExponent   = 4
	DefaultProvisionStreams           = true
	DefaultOpsAddr                    = ":9090"
)

type ServiceConfig struct {
	PageOfferNATSURL           string
	PageOfferNATSInboxPrefix   string
	PageOfferDurable           string
	PageOfferIntakeConcurrency int
	PageRWINATSURL             string
	PageRWINATSInboxPrefix     string
	PageRWIMaxBytes            int64
	PageRWIPartitionExponent   uint
	ProvisionsStreams          bool
	OpsAddr                    string
	ConnectionChannel          int
	StatementSignerURL         *url.URL
	Program                    pagerwicontract.PagerwiProgram
}

func (c ServiceConfig) BrokerPermissions() natspermissions.Permissions {
	return natspermissions.JoinedFrom(
		natspermissions.PullingFrom(
			pagescrapecontract.ScrapePageOffersStreamName, c.PageOfferDurable,
		),
		natspermissions.WatchingBacklogOf(pagerwicontract.PageRWIsStreamName),
		natspermissions.PublishingOn(
			pagerwicontract.PageRWISubject,
			pagescrapecontract.EveryIntakeReceiptSubject,
		),
	)
}

func LoadServiceConfig(getenv func(string) string) (ServiceConfig, error) {
	pageOfferNATSURL, err := envconfig.Required(getenv, EnvPageOfferNATSURL)
	if err != nil {
		return ServiceConfig{}, err
	}
	pageOfferIntakeConcurrency, err := envconfig.PositiveInt(
		getenv, EnvPageOfferIntakeConcurrency, DefaultPageOfferIntakeConcurrency,
	)
	if err != nil {
		return ServiceConfig{}, err
	}
	pageRWINATSURL, err := envconfig.Required(getenv, EnvPageRWINATSURL)
	if err != nil {
		return ServiceConfig{}, err
	}
	pageRWIMaxBytes, err := envconfig.ByteSize(getenv, EnvPageRWIMaxBytes, DefaultPageRWIMaxBytes)
	if err != nil {
		return ServiceConfig{}, err
	}
	pageRWIPartitionExponent, err := envconfig.PositiveInt(
		getenv, EnvPageRWIPartitionExponent, DefaultPageRWIPartitionExponent,
	)
	if err != nil {
		return ServiceConfig{}, err
	}
	provisionsStreams, err := envconfig.Bool(getenv, EnvProvisionStreams, DefaultProvisionStreams)
	if err != nil {
		return ServiceConfig{}, err
	}
	connectionChannel, err := envconfig.NonNegativeInt(
		getenv, EnvConnectionChannel, serviceconnections.NoChannel,
	)
	if err != nil {
		return ServiceConfig{}, err
	}
	statementSignerURL, err := envconfig.OptionalHTTPURL(getenv, EnvStatementSignerURL)
	if err != nil {
		return ServiceConfig{}, err
	}
	builtAt, err := envconfig.OptionalTime(getenv, EnvBuiltAt)
	if err != nil {
		return ServiceConfig{}, err
	}
	return ServiceConfig{
		PageOfferNATSURL:         pageOfferNATSURL,
		PageOfferNATSInboxPrefix: envconfig.String(getenv, EnvPageOfferNATSInboxPrefix, ""),
		PageOfferDurable: envconfig.String(
			getenv, EnvPageOfferDurable, DefaultPageOfferDurable,
		),
		PageOfferIntakeConcurrency: pageOfferIntakeConcurrency,
		PageRWINATSURL:             pageRWINATSURL,
		PageRWINATSInboxPrefix:     envconfig.String(getenv, EnvPageRWINATSInboxPrefix, ""),
		PageRWIMaxBytes:            pageRWIMaxBytes,
		PageRWIPartitionExponent:   uint(pageRWIPartitionExponent),
		ProvisionsStreams:          provisionsStreams,
		OpsAddr:                    envconfig.String(getenv, EnvOpsAddr, DefaultOpsAddr),
		ConnectionChannel:          connectionChannel,
		StatementSignerURL:         statementSignerURL,
		Program:                    pagerwicontract.PagerwiProgram{BuiltAt: builtAt},
	}, nil
}
