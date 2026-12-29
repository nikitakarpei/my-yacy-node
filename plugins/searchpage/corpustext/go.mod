module github.com/nikitakarpei/yacy-rwi-node/searchpageplugins/corpustext

go 1.27

replace github.com/nikitakarpei/yacy-rwi-node/searchdocument => ../../../services/corpustext/contract

replace github.com/nikitakarpei/yacy-rwi-node/searchpagecontract => ../../../services/searchpage/contract

require (
	github.com/nikitakarpei/yacy-rwi-node/searchdocument v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/searchpagecontract v0.0.0
)
