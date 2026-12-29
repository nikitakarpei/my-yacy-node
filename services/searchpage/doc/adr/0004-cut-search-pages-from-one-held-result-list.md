# 4. Cut search pages from one held result list

Date: 2026-12-29

## Status

Accepted

## Context

A new search for each page asks each source again, which costs money at some providers. When a
source fails on one page and answers on the next, the pages repeat and lose results.

## Decision

searchpage builds one ordered result list for a search and cuts each page from it. A search is the
query words, the language and the chosen sources.

- searchpage holds the list in memory for a time that the operator sets, also when a source failed. The
  number of held lists has a limit.
- Equal searches at the same moment share one build. The build does not end when the person who
  started it leaves.
- When a person opens the first page of a list with a failed source, searchpage asks only the failed
  sources again, except the paused ones, and orders the list again. Later pages ask no source.
- searchpage does not ask an incomplete source again while it holds the list.

## Consequences

- A person who goes through the pages of a search pays for one search.
- Pages can repeat or miss a result after the list expires, or when a failed source answers later.
- Held lists do not survive a restart.
- The terms of Brave Search allow only transient storage of results. An operator who reads them
  strictly sets a short time.
- searchpage has no login. Anyone who reaches it can spend the paid requests of a source.
