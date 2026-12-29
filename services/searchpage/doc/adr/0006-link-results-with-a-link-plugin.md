# 6. Link results with a link plugin

Date: 2026-12-29

## Status

Proposed

## Context

searchpage signs links to `visitcrawl` in its own code. Operators also want to send results to
other places, such as a private front end for one site.

## Decision

A link plugin is a third kind of plugin, `link`. An operator sets one link plugin or none. Without
one, each result links straight to its page.

| Command | Input | Output |
| --- | --- | --- |
| `check_configuration` | `{settings}` | `{}` or `{failure}` |
| `link_results` | `{settings, addresses: [address]}` | `{links: [link]}` |

- `links` has one link for each address, in the same order.
- A link is an HTTP URL or a path of the search page.
- searchpage runs the plugin for each page that it shows, because links can expire.
- After a failed run, results link straight to their pages, and the page shows a notice.

`SEARCHPAGE_LINKS` has the plugin and its settings. The plugin `visitcrawl` signs the visit links. Its
settings are `secret` and `lifetime`. They replace `VISITCRAWL_LINK_SECRET` and
`SEARCHPAGE_VISIT_LINK_LIFETIME` in searchpage. searchpage still sends `/visit` on to
`SEARCHPAGE_VISITCRAWL_URL`.

`yacypeer` sets the plugin `visitcrawl` in `SEARCHPAGE_BUILT_IN_LINKS`. `SEARCHPAGE_LINKS` of the
operator replaces it.

## Consequences

- A link plugin cannot hide, change or order results. The page shows the address of each result as
  the source gave it.
- A link plugin sees the secrets in its settings. A source plugin does not see its credentials.
- An operator of `yacypeer` who sets another link plugin gets no crawl of the visited pages.
- Each page needs one more plugin run.
