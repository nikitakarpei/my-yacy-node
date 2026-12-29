# 6. Choose what a result opens with a destination plugin

Date: 2026-12-29

## Status

Proposed

## Context

An operator wants a result to open another address, for example a private front end for one site.
Crawls of the visited pages must continue.

## Decision

A destination plugin is a third kind of plugin, `destination`. An operator sets one or none in
`SEARCHPAGE_DESTINATION`, as `{plugin, settings}`.

| Command | Input | Output |
| --- | --- | --- |
| `check_configuration` | `{settings}` | `{}` or `{failure}` |
| `choose_destinations` | `{settings, addresses: [address]}` | `{destinations: {<address>: <destination>}}` |

- `destinations` names only the results that open another address. It can be empty or absent.
- A key is copied from `addresses` without a change. A destination is an HTTP or HTTPS URL with a host.
- searchpage drops an entry with another key or another string, and the page shows a notice.
- After a failed run, results open the addresses of their sources, and the page shows a notice.
- `settings` is absent when the operator gives none.

searchpage runs the plugin for each page that it shows. The title opens the destination. The shown
address is the one of the source, and opens it.

The plugin does not know about visits. searchpage signs the visit links as before, and `visitcrawl`
[crawls the page of the source](../../../visitcrawl/doc/adr/0005-send-a-visit-on-to-a-destination.md).

The plugin `frontends` replaces the hosts that its settings name. It comes with the other plugins,
and nothing uses it by default.

## Consequences

- The crawl, the merge of equal results and the shown address keep the address of the source. A
  plugin that removes tracking parameters does not remove them from the crawl.
- `visitcrawl` still crawls the original site when a person opens a front end.
- Each page needs one more plugin run.
- Two addresses that a plugin changes to the same key get one destination, without a notice.
