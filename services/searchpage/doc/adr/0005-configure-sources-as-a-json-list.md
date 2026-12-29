# 5. Configure sources as a JSON list

Date: 2026-12-29

## Status

Accepted

## Context

An operator wants to use one plugin more than once, with different credentials. `yacypeer` has two
sources inside its process, and refuses variables that it sets itself.

## Decision

`SEARCHPAGE_SOURCES` is a JSON list of source entries:

| Field | Meaning |
| --- | --- |
| `shortcut` | Unique. `!br` limits a search to the source `br`. |
| `name` | What the page calls the source, for example in the notice that it failed. |
| `plugin` | The name of a plugin. `brave` is `brave.wasm` in `SEARCHPAGE_PLUGIN_DIRECTORY`, or else in `yacypeer`. |
| `url`, `result_limit`, `deadline`, `settings`, `credentials` | How to ask the source. |
| `explicit` | The source runs only when the query has its shortcut. |
| `disabled` | The source does not run. |

`SEARCHPAGE_ORDERING` has the ordering plugin and its settings. `SEARCHPAGE_RESULT_LIST_LIFETIME`
is how long searchpage keeps a result list in memory, for example `2m`.

`yacypeer` sets its own sources in `SEARCHPAGE_BUILT_IN_SOURCES`. An operator entry with the same
shortcut changes only the fields that it gives, or replaces the entry when it names another plugin.

An invalid entry, a missing plugin or a failed `check_configuration` stops the start. searchpage calls each
source directly.

## Consequences

- In `yacypeer`, two entries add Brave Search and disable the YaCy network.
- Queries to outside sources do not use the peer proxy. A proxy for each source can be a new field.
- In `yacypeer`, services inside the process hide hosts with the same names.
