# 17. Update dependencies with Renovate

Date: 2026-12-04

## Status

Accepted

## Context

The Go modules of this repository use each other through `replace` directives. An update of one
module makes the modules that depend on it stale. Dependabot does not tidy these modules.

## Decision

The Renovate app of Mend opens the pull requests that update dependencies, as
`.github/renovate.json` tells it. It tidies each dependent Go module. A major update waits for an
approval. GitHub Dependabot alerts stay the source of vulnerability alerts.

## Consequences

- A third-party app has write access to the repository.
- Renovate must be permitted to force-push its own branches.
