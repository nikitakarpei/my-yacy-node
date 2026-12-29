# searchpage sources

`SEARCHPAGE_SOURCES` is a JSON list. Each entry is a use of a plugin. You can use one plugin more than once:

| Field | Default | Meaning |
|---|---|---|
| `shortcut` | none | Lowercase letters and digits. `!ct` limits a search to the source `ct`. |
| `name` | none | What the page calls the source, such as `your crawled pages`. |
| `plugin` | none | `corpustext`, `yacysearch`, or the name of a `.wasm` file in the plugin directory. |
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

## Order of the results

`reciprocalrank` puts a result higher when more sources give it and when its place in them is
higher. Its `weights` change how much a source counts, where `1` is the default. For example:

```sh
SEARCHPAGE_ORDERING='{"settings":{"weights":{"ct":2}}}'
```
