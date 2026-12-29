# 4. Cut search pages from one kept result list

Date: 2026-12-29

## Status

Accepted

## Context

A new search for each page costs money at some providers. When a source fails on one page and
answers on the next, pages repeat and lose results.

## Decision

searchpage keeps one ordered result list in memory for each search, and cuts every page from it.
A search is the query words, the language and the chosen sources.

- The operator sets how long a list is kept. The number of lists has a limit.
- Equal searches at the same moment share one list.
- Opening the first page again asks only the failed and paused sources again. Later pages ask none.

## Consequences

- All pages of a search cost one search.
- Pages can shift when the list expires or a failed or paused source answers later.
- Brave Search allows only transient storage of results, so an operator can set a short time.
- There is no login. Anyone who reaches the page can spend paid requests.
