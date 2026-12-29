# 5. Send a visit on to a destination

Date: 2026-12-29

## Status

Proposed

## Context

A visit link has one address, which `visitcrawl` crawls and opens. A search page can want a result
to open another address, for example a private front end, while the original page is crawled.

## Decision

A visit link can have a `destination`. `visitcrawl` orders a crawl of `url` and redirects to
`destination`.

- The signature of such a link covers `expires`, `url` and `destination`, with a newline between them.
- A link without `destination` keeps its format, its signature and its meaning.

## Consequences

- Links from the SearXNG plugin work without a change.
- An older `visitcrawl` refuses links with a `destination`. Operators update it before the issuer.
- The person does not always open the page that is crawled.
