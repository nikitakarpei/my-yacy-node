module github.com/nikitakarpei/yacy-rwi-node/trustedserviceprograms

go 1.27.3

require (
	github.com/nikitakarpei/yacy-rwi-node/boundeddownload v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/companionapp v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/filereplacement v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/trustedappreleases v0.0.0
)

replace github.com/nikitakarpei/yacy-rwi-node/boundeddownload => ../boundeddownload

replace github.com/nikitakarpei/yacy-rwi-node/companionapp => ../companionapp

replace github.com/nikitakarpei/yacy-rwi-node/filereplacement => ../filereplacement

replace github.com/nikitakarpei/yacy-rwi-node/trustedappreleases => ../trustedappreleases
