# 5. Configure sources as a JSON list

Date: 2026-12-29

## Status

Accepted

## Context

An operator wants to use one source plugin more than once, with different credentials and
shortcuts. One variable for each setting of each source cannot express that. `yacypeer` runs two
sources inside its process, and refuses to start when the operator sets a variable that it sets itself.

## Decision

`SEARCHPAGE_SOURCES` holds a JSON list of source entries. An entry has these fields:

- `shortcut`: unique. `!br` limits a search to the source with the shortcut `br`.
- `name`: the text for the operator list and for notices.
- `plugin`: a bare name is a plugin that ships with searchpage. A name that ends in `.wasm` is a
  file in `SEARCHPAGE_PLUGIN_DIRECTORY`.
- `address`, `depth`, `deadline`, `settings` and `credentials`.
- `explicit`: the source runs only when the query names it.
- `off`: the source does not run.

`SEARCHPAGE_ORDERING` names the ordering plugin and its settings. `SEARCHPAGE_RESULT_LIST_HOLD` sets
how long searchpage holds a result list.

`yacypeer` describes its own two sources in `SEARCHPAGE_BUILT_IN_SOURCES`. An entry of the operator
with the same shortcut changes only the fields that it gives. When it names a different plugin, it
replaces the built-in entry.

searchpage loads only the plugins that an entry or the ordering names. An invalid entry, a missing
plugin or a failed `check` stops the start.

searchpage calls each source directly. In `yacypeer`, sources outside the process do not use the
peer proxy, and can have a private address.

## Consequences

- To add Brave Search and stop the YaCy network in `yacypeer`, an operator writes two entries, and does
  not need the addresses inside the process.
- Queries to an outside source leave from the address of the host, also when the operator sets a
  peer proxy. A proxy for each source can become a new field of an entry.
- The specification of `yacypeer` limits outbound requests to the peer proxy and to public
  addresses. It must except the sources that the operator names when plugins arrive.
- In `yacypeer`, the names of the services inside the process hide hosts with the same names.
- Credentials are in the environment of the process.
