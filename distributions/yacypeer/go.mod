module github.com/nikitakarpei/yacy-rwi-node/yacypeer

go 1.27.3

replace github.com/nikitakarpei/yacy-rwi-node/searchpagecontract => ../../services/searchpage/contract

require (
	github.com/klauspost/compress v1.20.4
	github.com/nats-io/nats-server/v2 v2.15.3
	github.com/nats-io/nats.go v1.55.0
	github.com/nikitakarpei/yacy-rwi-node/canonicalurl v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/companionprotocol v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/corpustext v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/crawlconsole v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/crawlscrapebridge v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/natstestserver v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/pagefetch v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/pagerwi v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/pagerwicontract v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/pagescrape v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/pagescrapecontract v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/searchpage v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/serviceruntime v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/vault v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/vaultengines/pebblevault v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/visitcrawl v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/wallclock v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/webuistyle v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/yacycrawler v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/yacymodel v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/yacynode v0.0.0
	github.com/nikitakarpei/yacy-rwi-node/yacyproto v0.0.0
	github.com/prometheus/client_golang v1.24.1
	github.com/prometheus/common v0.72.0
	github.com/prometheus/prometheus v0.315.1
	github.com/sirupsen/logrus v1.10.2
	github.com/stripe/smokescreen v0.0.5-0.20260706062719-a3294a6cc4e4
	rsc.io/qr v0.2.0
)

require (
	codeberg.org/readeck/go-readability/v2 v2.1.3 // indirect
	github.com/DataDog/datadog-go v4.5.1+incompatible // indirect
	github.com/DataDog/zstd v1.5.7 // indirect
	github.com/JohannesKaufmann/dom v0.3.2 // indirect
	github.com/JohannesKaufmann/html-to-markdown/v2 v2.5.3 // indirect
	github.com/Microsoft/go-winio v0.6.2 // indirect
	github.com/RaduBerinde/axisds v0.1.0 // indirect
	github.com/RaduBerinde/btreemap v0.0.0-20250419174037-3d62b7205d54 // indirect
	github.com/RoaringBitmap/roaring/v2 v2.14.5 // indirect
	github.com/andybalholm/cascadia v1.3.5 // indirect
	github.com/antithesishq/antithesis-sdk-go v0.9.0-default-no-op // indirect
	github.com/armon/go-proxyproto v0.0.0-20170620220930-48572f11356f // indirect
	github.com/beorn7/perks v1.0.1 // indirect
	github.com/bits-and-blooms/bitset v1.24.2 // indirect
	github.com/blevesearch/bleve/v2 v2.6.4 // indirect
	github.com/blevesearch/bleve_index_api v1.4.1 // indirect
	github.com/blevesearch/geo v0.2.8 // indirect
	github.com/blevesearch/go-faiss v1.1.5 // indirect
	github.com/blevesearch/go-porterstemmer v1.0.3 // indirect
	github.com/blevesearch/gtreap v0.1.1 // indirect
	github.com/blevesearch/mmap-go v1.2.0 // indirect
	github.com/blevesearch/scorch_segment_api/v2 v2.4.11 // indirect
	github.com/blevesearch/segment v0.9.1 // indirect
	github.com/blevesearch/snowballstem v0.9.0 // indirect
	github.com/blevesearch/upsidedown_store_api v1.0.2 // indirect
	github.com/blevesearch/vellum v1.2.1 // indirect
	github.com/blevesearch/zapx/v11 v11.4.3 // indirect
	github.com/blevesearch/zapx/v12 v12.4.3 // indirect
	github.com/blevesearch/zapx/v13 v13.4.3 // indirect
	github.com/blevesearch/zapx/v14 v14.4.3 // indirect
	github.com/blevesearch/zapx/v15 v15.4.3 // indirect
	github.com/blevesearch/zapx/v16 v16.3.4 // indirect
	github.com/blevesearch/zapx/v17 v17.2.5 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/clipperhouse/uax29/v2 v2.7.0 // indirect
	github.com/cloudflare/circl v1.6.5 // indirect
	github.com/cockroachdb/crlib v0.0.0-20241112164430-1264a2edc35b // indirect
	github.com/cockroachdb/errors v1.11.3 // indirect
	github.com/cockroachdb/logtags v0.0.0-20230118201751-21c54148d20b // indirect
	github.com/cockroachdb/pebble/v2 v2.1.7 // indirect
	github.com/cockroachdb/redact v1.1.5 // indirect
	github.com/cockroachdb/swiss v0.0.0-20260820225851-333444432258 // indirect
	github.com/cockroachdb/tokenbucket v0.0.0-20230807174530-cc333fc44b06 // indirect
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/dennwc/varint v1.0.0 // indirect
	github.com/digitorus/pkcs7 v0.0.0-20260914070511-d678ea5ea03f // indirect
	github.com/digitorus/timestamp v0.0.0-20260914073129-b4b58b92aa51 // indirect
	github.com/edsrzf/mmap-go v1.2.1-0.20241212181136-fad1cd13edbd // indirect
	github.com/facette/natsort v0.0.0-20181210072756-2cd4dd1e2dcb // indirect
	github.com/fxamacker/cbor/v2 v2.9.1 // indirect
	github.com/getsentry/sentry-go v0.27.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/go-shiori/dom v0.0.0-20230515143342-73569d674e1c // indirect
	github.com/gogo/protobuf v1.3.2 // indirect
	github.com/gogs/chardet v0.0.0-20211120154057-b7413eaefb8f // indirect
	github.com/golang/snappy v1.0.0 // indirect
	github.com/google/go-tpm v0.9.8 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/grafana/regexp v0.0.0-20250905093917-f7b3be9d1853 // indirect
	github.com/hashicorp/golang-lru/v2 v2.0.7 // indirect
	github.com/itlightning/dateparse v0.2.1 // indirect
	github.com/json-iterator/go v1.1.12 // indirect
	github.com/kr/pretty v0.3.1 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/kylelemons/godebug v1.1.0 // indirect
	github.com/minio/highwayhash v1.0.4 // indirect
	github.com/minio/minlz v1.0.1-0.20250507153514-87eb42fe8882 // indirect
	github.com/modern-go/concurrent v0.0.0-20180306012644-bacd9c7ef1dd // indirect
	github.com/modern-go/reflect2 v1.0.3-0.20250322232337-35a7c28c31ee // indirect
	github.com/mschoch/smat v0.2.0 // indirect
	github.com/munnerz/goautoneg v0.0.0-20191010083416-a7dc8b61c822 // indirect
	github.com/nats-io/jwt/v2 v2.8.3 // indirect
	github.com/nats-io/nkeys v0.4.17 // indirect
	github.com/nats-io/nuid v1.0.1 // indirect
	github.com/nikitakarpei/hardware-attested-statements/verifier v0.3.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/attestedstatements v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/documentextraction v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/intotostatements v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/optional v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/pageformats v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/pagesite v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/robotsmeta v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/searchdocument v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/searchpagecontract v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/spamassessment v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/stopwords v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/storedfields v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/textsnippet v0.0.0 // indirect
	github.com/nikitakarpei/yacy-rwi-node/yacycrawlcontract v0.0.0 // indirect
	github.com/patrickmn/go-cache v2.1.0+incompatible // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/prometheus/client_model v0.6.3 // indirect
	github.com/prometheus/procfs v0.22.0 // indirect
	github.com/redis/go-redis/v9 v9.22.0 // indirect
	github.com/rogpeppe/go-internal v1.14.1 // indirect
	github.com/rs/xid v1.2.1 // indirect
	github.com/stripe/goproxy v0.0.0-20260615103414-176e55e4af3b // indirect
	github.com/tetratelabs/wazero v1.12.0 // indirect
	github.com/transparency-dev/merkle v0.0.2 // indirect
	github.com/x448/float16 v0.8.4 // indirect
	go.etcd.io/bbolt v1.4.0 // indirect
	go.opentelemetry.io/auto/sdk v1.2.1 // indirect
	go.opentelemetry.io/otel v1.47.0 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	go.uber.org/atomic v1.11.0 // indirect
	go.yaml.in/yaml/v2 v2.4.4 // indirect
	golang.org/x/crypto v0.61.0 // indirect
	golang.org/x/exp v0.0.0-20260709172345-9ea1abe57597 // indirect
	golang.org/x/net v0.65.0 // indirect
	golang.org/x/oauth2 v0.37.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.51.0 // indirect
	golang.org/x/term v0.49.0 // indirect
	golang.org/x/text v0.45.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261019180522-ce908d29299b // indirect
	google.golang.org/protobuf v1.36.12 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	gopkg.in/yaml.v2 v2.4.0 // indirect
	k8s.io/apimachinery v0.37.0 // indirect
	k8s.io/client-go v0.37.0 // indirect
	k8s.io/klog/v2 v2.140.0 // indirect
	k8s.io/kube-openapi v0.0.0-20260721132016-d427ff9ee9ad // indirect
	k8s.io/utils v0.0.0-20260626114624-be93311217bd // indirect
	sigs.k8s.io/json v0.0.0-20250730193827-2d320260d730 // indirect
	sigs.k8s.io/randfill v1.0.0 // indirect
	sigs.k8s.io/structured-merge-diff/v6 v6.4.2 // indirect
	sigs.k8s.io/yaml v1.6.0 // indirect
)

replace github.com/nikitakarpei/yacy-rwi-node/canonicalurl => ../../libraries/canonicalurl

replace github.com/nikitakarpei/yacy-rwi-node/corpustext => ../../services/corpustext

replace github.com/nikitakarpei/yacy-rwi-node/crawlconsole => ../../services/crawlconsole

replace github.com/nikitakarpei/yacy-rwi-node/crawlscrapebridge => ../../services/crawlscrapebridge

replace github.com/nikitakarpei/yacy-rwi-node/documentextraction => ../../libraries/documentextraction

replace github.com/nikitakarpei/yacy-rwi-node/natstestserver => ../../libraries/natstestserver

replace github.com/nikitakarpei/yacy-rwi-node/pagefetch => ../../libraries/pagefetch

replace github.com/nikitakarpei/yacy-rwi-node/pageformats => ../../libraries/pageformats

replace github.com/nikitakarpei/yacy-rwi-node/pagescrape => ../../services/pagescrape

replace github.com/nikitakarpei/yacy-rwi-node/pagerwi => ../../services/pagerwi

replace github.com/nikitakarpei/yacy-rwi-node/pagerwicontract => ../../services/pagerwi/contract

replace github.com/nikitakarpei/yacy-rwi-node/pagescrapecontract => ../../services/pagescrape/contract

replace github.com/nikitakarpei/yacy-rwi-node/processenvironmentlease => ../../libraries/processenvironmentlease

replace github.com/nikitakarpei/yacy-rwi-node/robotsmeta => ../../libraries/robotsmeta

replace github.com/nikitakarpei/yacy-rwi-node/searchdocument => ../../services/corpustext/contract

replace github.com/nikitakarpei/yacy-rwi-node/serviceruntime => ../../libraries/serviceruntime

replace github.com/nikitakarpei/yacy-rwi-node/spamassessment => ../../libraries/spamassessment

replace github.com/nikitakarpei/yacy-rwi-node/stopwords => ../../libraries/stopwords

replace github.com/nikitakarpei/yacy-rwi-node/textsnippet => ../../libraries/textsnippet

replace github.com/nikitakarpei/yacy-rwi-node/storedfields => ../../libraries/storedfields

replace github.com/nikitakarpei/yacy-rwi-node/vault => ../../libraries/vault

replace github.com/nikitakarpei/yacy-rwi-node/vaultengines/memoryvault => ../../libraries/vaultengines/memoryvault

replace github.com/nikitakarpei/yacy-rwi-node/vaultengines/pebblevault => ../../libraries/vaultengines/pebblevault

replace github.com/nikitakarpei/yacy-rwi-node/wallclock => ../../libraries/wallclock

replace github.com/nikitakarpei/yacy-rwi-node/yacycrawlcontract => ../../services/yacycrawler/contract

replace github.com/nikitakarpei/yacy-rwi-node/yacycrawler => ../../services/yacycrawler

replace github.com/nikitakarpei/yacy-rwi-node/yacydhtsearch => ../../services/yacydhtsearch

replace github.com/nikitakarpei/yacy-rwi-node/yacymodel => ../../libraries/yacymodel

replace github.com/nikitakarpei/yacy-rwi-node/yacynode => ../../services/yacynode

replace github.com/nikitakarpei/yacy-rwi-node/yacyproto => ../../libraries/yacyproto

replace github.com/nikitakarpei/yacy-rwi-node/visitcrawl => ../../services/visitcrawl

replace github.com/nikitakarpei/yacy-rwi-node/searchpage => ../../services/searchpage

replace github.com/nikitakarpei/yacy-rwi-node/webuistyle => ../../libraries/webuistyle

replace github.com/nikitakarpei/yacy-rwi-node/companionprotocol => ../../libraries/companionprotocol

replace github.com/nikitakarpei/yacy-rwi-node/optional => ../../libraries/optional

replace github.com/nikitakarpei/yacy-rwi-node/attestedstatements => ../../libraries/attestedstatements

replace github.com/nikitakarpei/yacy-rwi-node/intotostatements => ../../libraries/intotostatements

replace github.com/nikitakarpei/yacy-rwi-node/pagesite => ../../libraries/pagesite
