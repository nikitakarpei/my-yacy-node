# 3. Order results with one ordering plugin

Date: 2026-12-29

## Status

Accepted

## Context

Sources give no scores that compare with each other. Operators want different orders, for
example by agreement between sources, by query words in titles, or by date.

## Decision

One ordering plugin puts the results of all sources in order. searchpage first merges the results
that have the same address in canonical form.

`check` gets `{settings, sources}`, with the shortcuts of the sources.

`order_results` gets `{settings, search, results}` and gives `{order: [index]}`. A result is
`{address, placements: [{source, position, title, snippet, publication_date}]}`.

- `results` holds each address once, with a placement for each source that gave it. `source` is the shortcut of
  the source, and `position` starts at 1.
- `order` names each index of `results` exactly once.
- When the run fails, searchpage alternates the sources by position, and the page says that the
  ordering failed.

The default plugin, `reciprocalrank`, adds up `1 / (60 + position)` over the sources of a result.
Its settings can give each source a weight.

## Consequences

- An ordering plugin cannot hide, add or repeat a result.
- An order by date works only for sources that give `publication_date`.
- Relevance signals that sources share later are new optional fields of a result.
- Each result shows the title and the first snippet of the first source that found it, whatever the
  order says.
