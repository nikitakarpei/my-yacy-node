# searchpage sources

`SEARCHPAGE_SOURCES` is a JSON list. Each entry is a use of a plugin. You can use one plugin more than once:

| Field | Default | Meaning |
|---|---|---|
| `shortcut` | none | Lowercase letters and digits. `!ct` limits a search to the source `ct`. |
| `name` | none | What the page calls the source, such as `your crawled pages`. |
| `plugin` | none | `corpustext`, `yacysearch`, `brave`, or the name of a `.wasm` file in the plugin directory. |
| `address` | none | HTTP URL of the source. |
| `depth` | `50` | Largest number of results that the page uses from the source. |
| `deadline` | `12s` | Longest time that a search waits for the source. |
| `settings` | none | Settings of the plugin. `corpustext` and `yacysearch` have none. |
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

`yacypeer` has the built-in sources `ct` and `ya`. To change one, give its shortcut and only the
fields that change. For example, this entry disables the YaCy network:

```sh
SEARCHPAGE_SOURCES='[{"shortcut":"ya","disabled":true}]'
```

## Brave Search

`brave` searches the web through the Brave Search API and needs a key. Brave can charge for each
request, and one request gives at most 20 results. Thus a `depth` of 20 makes one request for each
search. The `settings` can have a `country`, such as `DE`, and `safe_search`: `off`, `moderate` or
`strict`.

```sh
SEARCHPAGE_SOURCES='[
  {"shortcut":"ya","disabled":true},
  {"shortcut":"br","name":"Brave Search","plugin":"brave","address":"https://api.search.brave.com",
   "depth":20,"credentials":{"headers":{"X-Subscription-Token":"<your key>"}}}
]'
```

In `yacypeer`, this list adds Brave Search and disables the YaCy network.

## Order of the results

`reciprocalrank` puts a result higher when more sources give it and when its place in them is
higher. Its `weights` change how much a source counts, where `1` is the default. For example:

```sh
SEARCHPAGE_ORDERING='{"settings":{"weights":{"ct":2}}}'
```

## Your own plugins

A plugin is a WebAssembly program for WASI preview 1. Put its `.wasm` file in
`SEARCHPAGE_PLUGIN_DIRECTORY`. These records give the commands that it must answer:
[how a plugin runs](adr/0001-run-source-and-ordering-plugins-with-wazero.md),
[source plugins](adr/0002-let-source-plugins-describe-requests-in-steps.md), and
[ordering plugins](adr/0003-order-results-with-one-ordering-plugin.md).
