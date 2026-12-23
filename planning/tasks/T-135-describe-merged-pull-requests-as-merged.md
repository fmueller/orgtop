---
id: T-135-describe-merged-pull-requests-as-merged
title: Describe merged pull requests as merged
status: completed
priority: high
spec_ref: specs/v0.2.0.md#scope-aware-overview-and-stream
dependencies: []
updated_at: "2026-12-23T20:15:40Z"
---

# T-135-describe-merged-pull-requests-as-merged Describe merged pull requests as merged

## Description

GitHub now reports a merge as a pull-request event with the action `merged` and no
`merged` field. `pullRequestVerb` recognizes only `closed` with `merged: true`, so
OrgTop describes real merges as `updated #N`. Planned as FR-008 of v0.3.0 and moved
to v0.2.0 at the maintainer's request before that release was tagged.

## Acceptance

- `merged`, and `closed` with `merged: true`, read `merged #N`. `closed` without the
  flag reads `closed #N`.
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
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
- 2026-12-23T20:15:40Z: Merged action reads merged #N; regression case failed as 'updated #42' before the fix; task check passes.
- 2026-12-23T20:15:40Z: verification pass
