---
id: T-136-show-the-github-link-in-event-detail
title: Show the GitHub link in event detail
status: completed
priority: low
spec_ref: specs/v0.3.0.md#source-links
dependencies:
    - T-134-narrow-stream-by-category-actor-and-pull-request
updated_at: "2026-12-24T16:42:01Z"
---

# T-136-show-the-github-link-in-event-detail Show the GitHub link in event detail

## Description

Event detail names a pull request or commit but gives no way to reach it. Add the
link the adapter can build from validated identities. Implements FR-007.

## Acceptance

- A-010 holds.
- The domain event carries an optional link and no GitHub-specific rule.
- Detail for an event without a link is unchanged.

## Test Expectations

- Adapter table tests for each event type, a missing number, zero, a malformed and an
  all-zero SHA, and a payload whose URLs name another host.
- Detail rendering at a wide width and at one that wraps the link.

## Verification Notes

- Record focused test output, `task check`, and a detail capture.
- Red: with only `Event.Link` declared, `go test ./internal/domain ./internal/github
  ./internal/tui` failed the six linked cases of
  `TestNormalizeEventsBuildsLinksFromValidatedIdentities` and both widths of
  `TestStreamDetailShowsTheLinkAfterTheEntity`. Green: the three packages and
  `task check` pass.
- Gremlins v0.6.0 with the default mutators against `89b6178` killed all 12 mutants
  in the changed lines.
- Captures of the built program on live GitHub data, blank body lines removed. Push
  detail at `100x24`:

  ```text
  OrgTop · STREAM* · POLLING · cli/cli · updated 16:41:35
  Event: 31167256445
  Time: 2026-12-23T16:44:18Z · 23h
  Repository: cli/cli
  Category: push
  Actor: tidy-dev
  Entity: commit · b8a559fa03029440394f54d0ea01ec4dcf2dda61
  Link: https://github.com/cli/cli/commit/b8a559fa03029440394f54d0ea01ec4dcf2dda61
  Description: pushed commits to trunk
  Member: R1 cli/cli
  1 overview · 2 stream · 3 rain · tab switch · up/down scroll · pgup/pgdn page · esc back · q quit
  ```

  The same detail at `40x16`, where the link wraps:

  ```text
  OrgTop · STREAM* · POLLING · 1 scopes
  Event: 31167256445
  Time: 2026-12-23T16:44:18Z · 23h
  Repository: cli/cli
  Category: push
  Actor: tidy-dev
  Entity: commit · b8a559fa03029440394f54d
  0ea01ec4dcf2dda61
  Link: https://github.com/cli/cli/commit/
  b8a559fa03029440394f54d0ea01ec4dcf2dda61
  Description: pushed commits to trunk
  Member: R1 cli/cli
  esc back · q quit
  ```
- That link and one to a pull request, `https://github.com/cli/cli/pull/15436`,
  returned HTTP 200.
- No existing test expectation changed.

## Implementation Notes

- Files: `internal/domain/event.go`, `internal/github/normalize.go`,
  `internal/tui/stream_detail.go`, and their tests.
- Use `domain.NormalizeObjectSHA` and `Repository.String()`. A comment on a pull
  request is recognized by `issue.pull_request`, as `classifyIssueComment` does.
- Depends on the conditions task only to avoid parallel edits to Stream code.
- First cut if the release exceeds its appetite.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
- 2026-12-24T16:42:01Z: verification pass
- 2026-12-24T16:42:01Z: event detail shows a GitHub link for pull requests, reviews, comments, and pushes
