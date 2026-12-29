# 2. Let source plugins describe requests in steps

Date: 2026-12-29

## Status

Accepted

## Context

Providers differ in how they give more results: cursors, page numbers, tokens. A plugin has no
network.

## Decision

A source plugin plans requests and reads answers. searchpage sends the requests.

| Command | Input | Output |
| --- | --- | --- |
| `check_configuration` | `{address, settings, credential_names: {headers, query}}` | `{}` or `{failure}` |
| `plan_requests` | `{address, settings, search: {words, language}, depth, answers}` | `{requests: [{method, path, query, headers, body}]}` |
| `read_answers` | the same | `{results: [{title, address, snippet, publication_date}], failure, retry_after}` |

searchpage repeats `plan_requests` with all answers so far until it gives no requests, or until a
limit or the deadline of the source. Then it runs `read_answers` once.

Requests:

- The requests of one step go out at the same time. `answers` has one list for each step.
- `path` is empty or starts with `/`, and is added to `address`. A request or redirect cannot
  leave the scheme, host and port of `address`.
- `query` and `headers` map a name to a list of strings.
- searchpage adds the credentials, which are fixed headers or query values. The plugin gets only
  their names, and the log gets no URL, header or body.

Answers:

- An answer is `{status, headers, body}` with `body` in base64, or `{no_answer_reason}`:
  `timeout`, `connection_failure`, `size_limit` or `request_limit`.
- A search has at least 10 steps, 20 requests and 8 MiB of answers.

Results:

- The best result is first. `title` and `snippet` are plain text. `publication_date` is optional,
  in RFC 3339.
- searchpage drops results without an absolute HTTP or HTTPS address.
- `failure` is optional. With results the source is incomplete, without them it failed. The page
  shows a notice, and the log has the text.
- `retry_after` pauses a failed source for that many seconds, for all searches.

## Consequences

- A timeout on a later page keeps the earlier results.
- A login with a password, signed requests, and a second origin are not possible.
- searchpage does not space requests, so a limit of one each second can stop a source after its
  first step.
