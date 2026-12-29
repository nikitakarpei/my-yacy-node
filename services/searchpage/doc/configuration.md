# searchpage configuration

searchpage is configured entirely through environment variables.

## Page

| Variable | Default | Meaning |
|---|---|---|
| `SEARCHPAGE_LISTEN_ADDR` | `:8097` | Address that serves the search page and `/visit`. |
| `SEARCHPAGE_TAB_BAR` | none | JSON tab bar at the top of each page. Without it, the pages show no tab bar. |

Give each tab a `title` and a `url`: an HTTP URL, or a path on the same host such as
`/dashboards`. Mark the tab of the search page as `current`.
An `issueTrackerUrl` is optional. For example:

```sh
SEARCHPAGE_TAB_BAR='{"tabs":[{"title":"Search","url":"http://127.0.0.1:8097","current":true}]}'
```

## Sources

| Variable | Default | Meaning |
|---|---|---|
| `SEARCHPAGE_SOURCES` | none | JSON list of the [sources](sources.md) that the page searches. |
| `SEARCHPAGE_PLUGIN_DIRECTORY` | none | Directory with the plugins, one `.wasm` file for each. The container image sets it to `/usr/local/share/searchpage/plugins`, which has the plugins of this repository. |
| `SEARCHPAGE_PLUGIN_CACHE_DIRECTORY` | none | Directory that keeps the compiled plugins, so that the next start is faster. Only the service must be able to write to it. |
| `SEARCHPAGE_BUILT_IN_SOURCES` | none | JSON list of sources that a program around searchpage sets, such as `yacypeer`. |
| `SEARCHPAGE_ORDERING` | `{"plugin":"reciprocalrank"}` | JSON object with the `plugin` that orders the results and its `settings`. |
| `SEARCHPAGE_RESULT_LIST_LIFETIME` | `10m` | Time that the service keeps the results of a search in memory. All pages of a search come from them. |

## Visit links

| Variable | Default | Meaning |
|---|---|---|
| `SEARCHPAGE_VISITCRAWL_URL` | none | HTTP URL of `visitcrawl`, the address set in `VISITCRAWL_LISTEN_ADDR`. |
| `VISITCRAWL_LINK_SECRET` | none | Secret that signs the visit links. Set it to the same value as `visitcrawl`. |
| `SEARCHPAGE_VISIT_LINK_LIFETIME` | `24h` | Time that a visit link stays valid. |

Set both `SEARCHPAGE_VISITCRAWL_URL` and `VISITCRAWL_LINK_SECRET`, or neither. With both, a
person opens each result at `/visit` of the search page, and the service sends the visit on to
`visitcrawl`. With neither, each result links straight to its page.

## Operations

| Variable | Default | Meaning |
|---|---|---|
| `SEARCHPAGE_OPS_ADDR` | `:9090` | Address serving `/metrics`. |
| `LOG_LEVEL` | `INFO` | Log level. |
