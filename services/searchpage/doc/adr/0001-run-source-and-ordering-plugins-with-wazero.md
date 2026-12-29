# 1. Run source and ordering plugins with wazero

Date: 2026-12-29

## Status

Accepted

## Context

An operator wants to choose the sources of the search page, add a source, and change the order
of the results without a change to searchpage. searchpage also runs inside `yacypeer`, which is
one binary for Linux, macOS and Windows. The macOS and Windows binaries build without cgo.

## Decision

Result sources and result orderings are WebAssembly plugins. searchpage runs them with
`github.com/tetratelabs/wazero`, which is pure Go and needs only `golang.org/x/sys`. The two
sources that searchpage has today become plugins and ship with it.

A plugin is a WASI preview 1 command. It reads one JSON document on stdin, writes one on stdout,
and exits with 0. The first argument names the command.

- Each run is a new instance. A plugin keeps nothing between runs.
- A plugin gets no files, network or environment variables. Its clock and randomness are real.
- A different exit, an output that is not the expected document, or a run past its limits is a
  failed run. searchpage logs stderr at DEBUG.
- A plugin can rely on 64 MiB of memory and 1 second for each run. No run waits for a source:
  searchpage sends the requests between the runs, and that time counts only against the deadline
  of the source.

Each plugin answers two commands, which searchpage runs at start:

- `describe` gives `{kind, contract_version}`. `kind` is `source` or `ordering`, and
  `contract_version` is a whole number. Each kind has its own contract, with its own versions.
- `check` tells whether the plugin can work with what the operator configured. It gets one source
  entry, or the ordering settings, and gives `{}` when they are valid or `{failure}` with the
  reason. When two source entries use the same plugin, searchpage runs `check` for each.

searchpage accepts the current contract version and the one before it. Each side ignores the
fields that it does not know, and searchpage logs a WARN for them. A field that the other side can
ignore without a wrong result keeps the version. Every other change raises it.

## Consequences

- An author can write a plugin in each language that compiles to WASI, and needs no library of
  searchpage.
- A Go plugin is about 4.4 MB. A run takes 8 to 40 ms. The first start compiles each plugin
  for about 2 s; a compilation cache on disk makes later starts fast.
- A refused plugin stops the start. In `yacypeer` it stops the whole peer.
- A plugin sees each query of its source and chooses each link that it returns. An operator must
  install only plugins that they trust.
