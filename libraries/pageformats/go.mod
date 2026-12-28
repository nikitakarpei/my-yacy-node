module github.com/nikitakarpei/yacy-rwi-node/pageformats

go 1.27

require (
	codeberg.org/readeck/go-readability/v2 v2.1.3
	github.com/JohannesKaufmann/html-to-markdown/v2 v2.5.3
	github.com/nikitakarpei/yacy-rwi-node/canonicalurl v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/documentextraction v0.0.0
	golang.org/x/net v0.65.0
)

require (
	github.com/JohannesKaufmann/dom v0.3.2 // indirect
	github.com/andybalholm/cascadia v1.3.5 // indirect
	github.com/go-shiori/dom v0.0.0-20230515143342-73569d674e1c // indirect
	github.com/gogs/chardet v0.0.0-20211120154057-b7413eaefb8f // indirect
	github.com/itlightning/dateparse v0.2.1 // indirect
	github.com/stretchr/testify v1.11.1 // indirect
	golang.org/x/text v0.45.0 // indirect
)

replace github.com/nikitakarpei/yacy-rwi-node/canonicalurl => ../../libraries/canonicalurl

replace github.com/nikitakarpei/yacy-rwi-node/documentextraction => ../../libraries/documentextraction
