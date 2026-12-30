# searchpage JSON results

Add `format=json` to a search to get its results as a JSON document. Programs that read the JSON
results of SearXNG can use the same address:

```sh
curl 'http://127.0.0.1:8097/search?q=yacy&format=json'
```

## Parameters

| Parameter | Default | Meaning |
|---|---|---|
| `q` | none | The query. The operators of the search page also work here. |
| `format` | none | Set it to `json`. Any other value gives the HTML page. |
| `pageno` | `1` | Number of the page. |
| `language` | all languages | Language of the pages, such as `de` or `de-DE`. The service uses only the first part. A language operator in the query replaces it. |

The service ignores all other parameters, for example `categories`, `time_range` and
`safesearch`. It accepts only GET requests.

## Document

| Field | Meaning |
|---|---|
| `query` | The query without its operators. |
| `results` | The results of the page, in the order that the ordering plugin gives. |
| `unresponsive_engines` | A pair of name and message for each source that failed, is paused, or gave only a part of its results. |
| `answers`, `corrections`, `infoboxes`, `suggestions` | Always empty lists. |

Each result has these fields:

| Field | Meaning |
|---|---|
| `url` | URL of the page. It does not go through `visitcrawl`. |
| `title` | Title of the page. |
| `content` | Text from the page, without marks on the query words. |
| `engines` | Names of the sources that gave the result. |
| `positions` | Position of the result in each of these sources, in the same order. With `site:`, only the results of the site count. |
| `engine` | The first name in `engines`. |
| `publishedDate` | Date of publication. The field is absent when no source gives the date. |

The search page puts the results of one host together. The JSON document does not: it is a plain
list with at most 10 results on each page. Thus `pageno=2` can give other results here than on
the search page.

When `pageno` is higher than the last page, `results` is an empty list.

## Errors

The service answers with status 400 and an `error` text when the query has no words, or when each
source needs its shortcut and the query has none.
