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
| `SEARCHPAGE_SOURCES` | none | JSON list of the sources that the page searches. |
| `SEARCHPAGE_PLUGIN_DIRECTORY` | none | Directory with the plugins, one `.wasm` file for each. The container image sets it to `/usr/local/share/searchpage/plugins`, which has the plugins of this repository. |
| `SEARCHPAGE_PLUGIN_CACHE_DIRECTORY` | none | Directory that keeps the compiled plugins, so that the next start is faster. Only the service must be able to write to it. |
| `SEARCHPAGE_BUILT_IN_SOURCES` | none | JSON list of sources that a program around searchpage sets, such as `yacypeer`. |

Each source is a use of a plugin. You can use one plugin more than once:

| Field | Default | Meaning |
|---|---|---|
| `shortcut` | none | Lowercase letters and digits. `!ct` limits a search to the source `ct`. |
| `name` | none | What the page calls the source, such as `your crawled pages`. |
| `plugin` | none | Name of the plugin. `brave` is the file `brave.wasm` in the plugin directory. `yacypeer` also has plugins of its own. |
| `address` | none | HTTP URL of the source. |
| `depth` | `50` | Largest number of results that the page uses from the source. |
| `deadline` | `12s` | Longest time that a search waits for the source. |
| `settings` | none | Settings of the plugin. See its documentation below. |
| `credentials` | none | `headers` and `query` values that go with each request, such as a key. |
| `explicit` | `false` | Search the source only when the query has its shortcut. |
| `disabled` | `false` | Do not search the source, and do not show its shortcut. |

For example:

```sh
SEARCHPAGE_SOURCES='[
  {"shortcut":"ct","name":"your crawled pages","plugin":"corpustext","address":"http://corpustext:8096"},
  {"shortcut":"ya","name":"the YaCy network","plugin":"yacysearch","address":"http://yacydhtsearch:8080"}
]'
```

Set the `deadline` of `yacydhtsearch` above `YACYDHTSEARCH_QUERY_BUDGET`. The service does not
start without a source that is not disabled, or when a plugin rejects its configuration.

These plugins are in this repository:

| Plugin | What it does |
|---|---|
| [`corpustext`](../../../plugins/searchpage/corpustext/doc/configuration.md) | Searches the crawled pages. |
| [`yacysearch`](../../../plugins/searchpage/yacysearch/doc/configuration.md) | Searches the YaCy network. |
| [`reciprocalrank`](../../../plugins/searchpage/reciprocalrank/doc/configuration.md) | Orders the results of all sources. |

`yacypeer` has the built-in sources `ct` and `ya`. To change one, give its shortcut and only the
fields that change. For example, this entry disables the YaCy network:

```sh
SEARCHPAGE_SOURCES='[{"shortcut":"ya","disabled":true}]'
```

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
