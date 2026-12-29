# brave plugin configuration

`brave` searches the web through the Brave Search API and needs a key. Brave can charge for each
request, and one request gives at most 20 results. Thus a `result_limit` of 20 makes one request for each
search. The `settings` can have a `country`, such as `DE`, and `safe_search`: `off`, `moderate` or
`strict`.

```sh
SEARCHPAGE_SOURCES='[
  {"shortcut":"ya","disabled":true},
  {"shortcut":"br","name":"Brave Search","plugin":"brave","url":"https://api.search.brave.com",
   "result_limit":20,"credentials":{"headers":{"X-Subscription-Token":"<your key>"}}}
]'
```

In `yacypeer`, this list adds Brave Search and disables the YaCy network.
