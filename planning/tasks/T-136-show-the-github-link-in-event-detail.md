---
id: T-136-show-the-github-link-in-event-detail
title: Show the GitHub link in event detail
status: todo
priority: low
spec_ref: specs/v0.3.0.md#event-wording-and-source-links
dependencies:
    - T-134-narrow-stream-by-category-actor-and-pull-request
updated_at: "2026-12-23T19:31:47Z"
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

## Implementation Notes

- Files: `internal/domain/event.go`, `internal/github/normalize.go`,
  `internal/tui/stream_detail.go`, and their tests.
- Use `domain.NormalizeObjectSHA` and `Repository.String()`. A comment on a pull
  request is recognized by `issue.pull_request`, as `classifyIssueComment` does.
- Depends on the conditions task only to avoid parallel edits to Stream code. The
  merge-wording task edits the same `normalize.go`; do not run the two in parallel.
- First cut if the release exceeds its appetite.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
