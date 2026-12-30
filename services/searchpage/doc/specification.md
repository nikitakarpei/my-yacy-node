# searchpage — Technical Specification

## Context

`searchpage` is a search page for a person who tries the peer or runs a home server. It searches
the sources that the operator sets, such as the YaCy network and the crawled pages, and it shows
the results on one page that the server renders. A plugin knows how to search one kind of source.

## Non-Goals

* Settings that a person keeps, or a login.
* Images, news, maps, filters by date, or suggestions while a person types.
* Running JavaScript in the browser.
* Showing texts in a language other than English.

## Functional Requirements

* The service SHALL show the search box at `/` and at `/search`.
* The list of search operators SHALL be open before a search and closed on the results.
* When the operator sets a tab bar, each page SHALL show it at the top and mark its own tab.
* The service SHALL read the query from the `q` parameter and the page number from the `pageno`
  parameter. A page number that is not a positive number SHALL mean the first page.
* The service SHALL search only the sources that the operator sets, and SHALL NOT start
  without one.
* A `!` and the shortcut of a source SHALL limit a search to that source, and more than one to
  those sources. A query without one SHALL search every source that is not explicit.
* A `+!` and the shortcut of a source SHALL add that source to the other sources of the query.
* The service SHALL say so when a query without a shortcut finds only explicit sources.
* A disabled source SHALL NOT be searched.
* The operator `:xx` SHALL limit a search to pages in the language `xx`. The default is all.
* The operator `site:example.com` SHALL limit a search to `example.com` and its subdomains.
* An operator that names no enabled source, language or site SHALL stay a query word.
* The service SHALL show the results of the chosen sources in one list, in the order that the
  ordering plugin gives. The operator sets the ordering plugin.
* When the ordering plugin fails, the list SHALL alternate the sources by position, and the page
  SHALL show a notice.
* The results of one host SHALL show together, at the place of its best result. The page SHALL
  show at most four of them, and SHALL link a search of that host when there are more.
* With `site:`, the page SHALL show each result at its own place.
* A page SHALL NOT repeat a URL or a host group that an earlier page of the same search shows.
* The service SHALL keep the list of a search for a time that the operator sets, and SHALL ask no
  source for a later page while it keeps the list. Equal searches SHALL share one list.
* The first page of a kept list SHALL ask only the sources that failed or were paused again.
* The list SHALL show a URL that more than one source gives once.
* The service SHALL show a notice above the results for each chosen source that failed, gave only
  a part of its results, or is paused.
* A source that asks for a pause SHALL NOT be asked again before the pause ends.
* The service SHALL send the credentials of a source only to the URL of that source, and
  SHALL NOT give them to the plugin or to the log.
* The service SHALL NOT start when a plugin is missing or rejects its configuration.
* The service SHALL say that there are no results only when every chosen source answered and
  none gave a result.
* The service SHALL show the query words in a snippet in bold.
* The service SHALL link the next page while there is one, and the previous page.
* When the operator sets `visitcrawl`, a result that a person opens SHALL go through
  `visitcrawl` to the result page, and a person SHALL need to reach only the search page.
* When the operator does not set `visitcrawl`, a result SHALL link straight to its page.
* A result SHALL open its page in a new tab.
* The service SHALL give the results as a [JSON document](json-results.md) when a program
  asks for them.
* The service SHALL serve an OpenSearch description, so that a browser can add the page as a
  search engine.

## Non-Functional Requirements

* A search SHALL take no longer than the slowest chosen source, up to a bound for each source.
* The service SHALL NOT send the query to the page that a person opens from a result.

## Known Limitations

* The pages of a search can change after the kept list expires, or when a source that failed
  or was paused answers later.
* There is no login. Anyone who reaches the page can search. With `visitcrawl`, they can also
  make the crawler visit the pages of the results.
* A search waits for its slowest source, up to the deadline that the operator sets.
* The YaCy network gives at most the results that one ranking of `yacydhtsearch` holds.
* A search shows no more results than the limit that the operator sets for each source.
* A source that cannot search one site gives only the pages of it that the query words find.
* The page shows the titles that the sources give as they are.
* When the operator sets `visitcrawl` and it does not answer, a result link does not open.
