# 1. Run source and ordering plugins with wazero

Date: 2026-12-29

## Status

Accepted

## Context

An operator wants to add a source or change the order of results without a change to searchpage.
`yacypeer` runs searchpage in one binary, which builds without cgo for macOS and Windows.

## Decision

Sources and orderings are WebAssembly plugins, run with `github.com/tetratelabs/wazero`, which is
pure Go. The two sources of today become plugins.

searchpage has the contract and runs the plugins, but it has no plugin of its own. `yacypeer` has
plugins in its binary, and the container image of searchpage has them as files.

A plugin is a WASI preview 1 command. Its first argument names the command. It reads JSON on
stdin, writes JSON on stdout, and exits with 0. Anything else is a failed run.

- Each run is a new instance, without files, network or environment variables.
- A run has at least 64 MiB of memory and 5 seconds. searchpage sends requests between runs.
- stderr goes to the log at DEBUG.

searchpage runs two commands of each plugin at start:

- `describe` gives `{kind, contract_version}`. `kind` is `source` or `ordering`.
- `check_configuration` gets a source entry or the ordering settings, and gives `{}` or `{failure}`.

Each kind has its own contract versions. searchpage accepts the current one and the one before.
Both sides ignore unknown fields. A change that they cannot ignore safely raises the version.

## Consequences

- A plugin can be in any language that compiles to WASI.
- A Go plugin is about 4.4 MB, compiles at start in 2 s of processor time, and runs in 8 to 40 ms.
- A run needs about half a second for each MiB of answers.
- A refused plugin stops searchpage, and in `yacypeer` the whole peer.
- A plugin sees the queries and chooses the links. Operators must trust it.
