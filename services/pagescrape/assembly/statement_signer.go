package pagescrapeassembly

import (
	statementsignershttp "github.com/nikitakarpei/yacy-rwi-node/attestedstatements/statementsigners/http"
	statementsigningobserversapplog "github.com/nikitakarpei/yacy-rwi-node/attestedstatements/statementsigningobservers/applog"
)

func (c ServiceConfig) StatementSignerOver(dial Dial) StatementSigner {
	if c.StatementSignerURL == nil {
		return nil
	}

	return statementsignershttp.New(
		c.StatementSignerURL, dial, statementsigningobserversapplog.StatementSigningLog{},
	)
}
