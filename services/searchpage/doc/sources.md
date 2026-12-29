# searchpage sources

`SEARCHPAGE_SOURCES` is a JSON list. Each entry is a use of a plugin. You can use one plugin more than once:

| Field | Default | Meaning |
|---|---|---|
| `shortcut` | none | Lowercase letters and digits. `!ct` limits a search to the source `ct`, and `+!ct` adds it to the other sources. |
| `name` | none | What the page calls the source, such as `your crawled pages`. |
| `plugin` | none | Name of the plugin. `brave` is the file `brave.wasm` in the plugin directory. `yacypeer` also has plugins of its own. |
| `url` | none | HTTP URL of the source. |
| `result_limit` | `50` | Largest number of results that the page uses from the source. |
| `deadline` | `12s` | Longest time that a search waits for the source. |
| `settings` | none | Settings of the plugin. See its documentation below. |
| `credentials` | none | `headers` and `query` values that go with each request, such as a key. |
| `explicit` | `false` | Search the source only when the query has its shortcut. |
| `disabled` | `false` | Do not search the source, and do not show its shortcut. |

For example:

```sh
SEARCHPAGE_SOURCES='[
  {"shortcut":"ct","name":"your crawled pages","plugin":"corpustext","url":"http://corpustext:8096"},
  {"shortcut":"ya","name":"the YaCy network","plugin":"yacysearch","url":"http://yacydhtsearch:8080"}
]'
```

Set the `deadline` of `yacydhtsearch` above `YACYDHTSEARCH_QUERY_BUDGET`. The service does not
start without a source that is not disabled, or when a plugin rejects its configuration.

These plugins are in this repository:

| Plugin | What it does |
|---|---|
| [`corpustext`](../../../plugins/searchpage/corpustext/doc/configuration.md) | Searches the crawled pages. |
| [`yacysearch`](../../../plugins/searchpage/yacysearch/doc/configuration.md) | Searches the YaCy network. |
| [`brave`](../../../plugins/searchpage/brave/doc/configuration.md) | Searches the web through the Brave Search API. |
| [`mwmbl`](../../../plugins/searchpage/mwmbl/doc/configuration.md) | Searches the web through the Mwmbl API. |
| [`reciprocalrank`](../../../plugins/searchpage/reciprocalrank/doc/configuration.md) | Orders the results of all sources. |

`yacypeer` has the built-in sources `ct`, `ya`, and `mw`, which is explicit. To change
one, give its shortcut and only the fields that change. For example, this entry disables the YaCy network:

```sh
SEARCHPAGE_SOURCES='[{"shortcut":"ya","disabled":true}]'
```

## Your own plugins

A plugin is a WebAssembly program for WASI preview 1. Put its `.wasm` file in
`SEARCHPAGE_PLUGIN_DIRECTORY`. A file there replaces the plugin of `yacypeer` with the same name.
These records give the commands that it must answer:
[how a plugin runs](adr/0001-run-source-and-ordering-plugins-with-wazero.md),
[source plugins](adr/0002-let-source-plugins-describe-requests-in-steps.md), and
[ordering plugins](adr/0003-order-results-with-one-ordering-plugin.md).
