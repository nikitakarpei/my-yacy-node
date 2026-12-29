# 3. Order results with one ordering plugin

Date: 2026-12-29

## Status

Accepted

## Context

Sources give no scores that compare. Operators want different orders, for example by agreement
between sources, by query words, or by date.

## Decision

searchpage merges results with the same canonical address. One ordering plugin then orders them.

| Command | Input | Output |
| --- | --- | --- |
| `check_configuration` | `{settings, sources: [shortcut]}` | `{}` or `{failure}` |
| `order_results` | `{settings, search, results: [{address, placements}]}` | `{order: [index]}` |

- `placements` has `{source, position, title, snippet, publication_date}` for each source that gave
  the result. `position` starts at 1.
- `order` names each result exactly once.
- After a failed run, searchpage alternates the sources by position, and the page shows a notice.

The default plugin is `reciprocalrank`: reciprocal rank fusion with an optional weight for each source.

## Consequences

- An ordering plugin cannot hide, add or repeat a result.
- An order by date needs sources that give dates.
- Shared relevance signals can become optional fields of a placement.
