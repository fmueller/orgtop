---
id: T-135-describe-merged-pull-requests-as-merged
title: Describe merged pull requests as merged
status: todo
priority: high
spec_ref: specs/v0.3.0.md#event-wording-and-source-links
dependencies:
    - T-131-ready-the-documentation-guards-for-v0-3-0
updated_at: "2026-12-23T19:31:47Z"
---

# T-135-describe-merged-pull-requests-as-merged Describe merged pull requests as merged

## Description

GitHub now reports a merge as a pull-request event with the action `merged` and no
`merged` field. `pullRequestVerb` recognizes only `closed` with `merged: true`, so
OrgTop describes real merges as `updated #N`. Implements FR-008.

## Acceptance

- A-011 holds for all three payload forms.
- Other actions keep their current wording.

## Test Expectations

- Table cases in `internal/github/normalize_test.go`. The `merged` case fails without
  the fix.

## Verification Notes

- Record the failing and passing test, and `task check`.

## Implementation Notes

- File: `internal/github/normalize.go` (`pullRequestVerb`).
- Observed on 2026-12-23 in `cli/cli`, `grafana/grafana`, and `kubernetes/kubernetes`
  event pages.
- Independent of the Stream work. If the maintainer ships this fix in v0.2.0, follow
  the cut steps in the spec's Appetite section.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
