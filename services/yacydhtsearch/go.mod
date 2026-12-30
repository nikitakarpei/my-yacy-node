module github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch

go 1.27

require (
	github.com/alicebob/miniredis/v2 v2.39.0
	github.com/hashicorp/golang-lru/v2 v2.0.7
	github.com/klauspost/compress v1.20.4
	github.com/nikitakarpei/yacy-rwi-node/canonicalurl v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/documentextraction v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/pagefetch v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/pageformats v0.0.0-00010101000000-000000000000
	github.com/nikitakarpei/yacy-rwi-node/pagesite v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/robotsmeta v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/serviceruntime v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/spamassessment v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/stopwords v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/textsnippet v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/wallclock v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/yacymodel v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/yacyproto v0.0.0
	github.com/prometheus/client_golang v1.23.2
	github.com/redis/go-redis/v9 v9.22.0
	golang.org/x/net v0.65.0
)

require (
	codeberg.org/readeck/go-readability/v2 v2.1.3 // indirect
	github.com/JohannesKaufmann/dom v0.3.2 // indirect
	github.com/JohannesKaufmann/html-to-markdown/v2 v2.5.3 // indirect
	github.com/andybalholm/cascadia v1.3.5 // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/cloudflare/circl v1.6.5 // indirect
	github.com/go-shiori/dom v0.0.0-20230515143342-73569d674e1c // indirect
	github.com/gogs/chardet v0.0.0-20211120154057-b7413eaefb8f // indirect
	github.com/itlightning/dateparse v0.2.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/nikitakarpei/yacy-rwi-node/optional v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/storedfields v0.0.0 // indirect
	github.com/prometheus/client_model v0.6.2 // indirect
	github.com/prometheus/common v0.66.1 // indirect
	github.com/prometheus/procfs v0.16.1 // indirect
	github.com/rogpeppe/go-internal v1.11.0 // indirect
	github.com/yuin/gopher-lua v1.1.1 // indirect
	go.uber.org/atomic v1.11.0 // indirect
	go.yaml.in/yaml/v2 v2.4.2 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace github.com/nikitakarpei/yacy-rwi-node/serviceruntime => ../../libraries/serviceruntime

replace github.com/nikitakarpei/yacy-rwi-node/stopwords => ../../libraries/stopwords

replace github.com/nikitakarpei/yacy-rwi-node/textsnippet => ../../libraries/textsnippet

replace github.com/nikitakarpei/yacy-rwi-node/yacymodel => ../../libraries/yacymodel

replace github.com/nikitakarpei/yacy-rwi-node/yacyproto => ../../libraries/yacyproto

replace github.com/nikitakarpei/yacy-rwi-node/canonicalurl => ../../libraries/canonicalurl

replace github.com/nikitakarpei/yacy-rwi-node/documentextraction => ../../libraries/documentextraction

replace github.com/nikitakarpei/yacy-rwi-node/pagefetch => ../../libraries/pagefetch

replace github.com/nikitakarpei/yacy-rwi-node/pageformats => ../../libraries/pageformats

replace github.com/nikitakarpei/yacy-rwi-node/robotsmeta => ../../libraries/robotsmeta

replace github.com/nikitakarpei/yacy-rwi-node/spamassessment => ../../libraries/spamassessment

replace github.com/nikitakarpei/yacy-rwi-node/wallclock => ../../libraries/wallclock

replace github.com/nikitakarpei/yacy-rwi-node/optional => ../../libraries/optional

replace github.com/nikitakarpei/yacy-rwi-node/storedfields => ../../libraries/storedfields

replace github.com/nikitakarpei/yacy-rwi-node/pagesite => ../../libraries/pagesite
