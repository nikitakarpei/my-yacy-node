# 2. Let source plugins describe requests in steps

Date: 2026-12-29

## Status

Accepted

## Context

Search providers differ in more than their answers. Some give a cursor for the next page, some
say whether more pages exist, and some bill each request. A plugin has no network, and its
output can contain text that a person typed.

## Decision

A source plugin describes requests and reads answers. searchpage sends the requests.

`check` gets `{address, settings, credential_names: {headers, query}}`.

Two more commands take a search through the source. Both get
`{address, settings, search: {words, language}, depth, answers}`. `answers` holds one list for each
step so far, and is empty at first.

- `plan_requests` gives `{requests: [{method, path, query, headers, body}]}`. searchpage sends them at the
  same time, adds their answers to `answers`, and runs `plan_requests` again. That is one step. No
  requests mean that the plugin needs no more answers.
- `read_answers` gives `{results: [{title, address, snippet, publication_date}], failure, retry_after}`, best
  result first. searchpage runs it once, after the last step.

`failure` is optional, and says why results are missing. With results the source is incomplete, and
without results it failed. `retry_after` is an optional number of seconds for a source that failed.

### Requests

- `address` is an HTTP or HTTPS URL without a query. `path` is empty, or starts with `/` and is
  percent-encoded. searchpage joins the two with one `/`. It refuses a request to a different
  scheme, host or port, and does not follow a redirect to one.
- `query` and `headers` map a name to a list of strings. searchpage encodes the query. `body` is text.
- searchpage sets `Host`, `Accept-Encoding` and the connection headers.
- searchpage adds the credentials of the source to each request. A credential is a fixed header or
  query value. The plugin gets only the names. searchpage logs no URL, header or body.

### Answers

- An answer is `{status, headers, body}`, with a list of values for each header and `body` in
  base64, or `{no_answer_reason}` with `timeout`, `connection_failure`, `size_limit` or `request_limit`.
- A plugin can rely on 10 steps, 20 requests and 8 MiB of answers for each search.
- At a limit or at the deadline of the source, searchpage asks for no more requests and runs
  `read_answers` with the answers that it has.

### Results

- `words` is a list of strings. `language` is two lowercase letters or empty.
- `title` and `snippet` are plain text, and searchpage cuts long ones. `publication_date`
  is the optional date of the page in RFC 3339, for an ordering by date.
- searchpage drops a result without an absolute HTTP or HTTPS address, keeps the best position of
  an address that comes twice, and uses at most `depth` results.
- `retry_after` pauses the source for all searches, until that time or a restart. A paused source
  counts as failed, and its notice says until when. A failure without `retry_after` belongs to one search.
- The page shows a notice for a failed or incomplete source. The texts of the plugin go to the log.

## Consequences

- Pages, cursors, tokens from a first request, GraphQL and feeds need no change to the contract.
- A timeout on a later page keeps the results of the pages before it.
- A login with a password, and requests signed with a key, need a new contract.
- A source has one origin.
- searchpage does not space requests. A provider that allows one request each second can give only
  the results of its first step.
- A provider that answers 200 without results when it failed looks like a search without results.
