# 18. Build the searchpage plugins with a pinned TinyGo

Date: 2026-12-30

## Status

Accepted

## Context

searchpage keeps the machine code of each plugin in memory. Go puts its full runtime into each
program, so a plugin that makes one request is a file of 4.5 MB and takes about 18 MiB of
memory. searchpage with three sources used more memory than SearXNG.

## Decision

- `tools/tools.lock` pins `tinygo`, and `tools/install tinygo` fetches only TinyGo.
- `plugins/searchpage/build` compiles the plugins with TinyGo for `wasip1`, without a goroutine
  scheduler and without debug data.
- The plugins stay Go code. Their unit tests and linters use the pinned Go.

## Consequences

- TinyGo 0.45.0 becomes a pinned build tool. It takes 1.3 GB in `.toolchain`.
- A plugin is a file of 0.6 to 0.7 MB.
- A plugin of this repository cannot start a goroutine: TinyGo does not compile it.
- TinyGo supports only some Go versions. An update of Go waits until TinyGo supports it.
- TinyGo does not have all of the standard library. A test must run the compiled form of each
  plugin.
- One plugin takes some 15 s to compile.
- Plugins of an operator can still come from any compiler for WASI.
