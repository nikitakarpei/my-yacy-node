module github.com/nikitakarpei/yacy-rwi-node/denials

go 1.27.3

require (
	github.com/nikitakarpei/yacy-rwi-node/boundeddownload v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/filereplacement v0.0.0
)

replace github.com/nikitakarpei/yacy-rwi-node/boundeddownload => ../boundeddownload

replace github.com/nikitakarpei/yacy-rwi-node/filereplacement => ../filereplacement
