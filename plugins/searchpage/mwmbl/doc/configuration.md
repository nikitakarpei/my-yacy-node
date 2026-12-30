# mwmbl plugin configuration

`mwmbl` searches the web through the API of Mwmbl, a search engine without advertisements. It
makes one request for each search. The plugin has no `settings`. Mwmbl does not
tell the language of a page. Thus a search in one language, such as `:de`, gets no results from it.
Mwmbl cannot search one site. Thus a search with `site:` shows only the pages of that site that
Mwmbl finds for the query words.

```sh
SEARCHPAGE_SOURCES='[
  {"shortcut":"mw","name":"Mwmbl","plugin":"mwmbl","url":"https://mwmbl.org"}
]'
```

In `yacypeer`, this list adds Mwmbl to the built-in sources. Mwmbl needs no key. To use the
quota of an account, add its key:

```json
"credentials":{"headers":{"X-API-Key":"<your key>"}}
```
