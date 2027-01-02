---
id: T-131-ready-the-documentation-guards-for-v0-3-0
title: Ready the documentation guards for v0.3.0
status: completed
priority: high
spec_ref: specs/v0.3.0.md#investigation-documentation-and-readiness
dependencies: []
updated_at: "2026-12-24T13:34:46Z"
---

# T-131-ready-the-documentation-guards-for-v0-3-0 Ready the documentation guards for v0.3.0

## Description

Activating v0.3.0 fails two tests in `internal/toolchain/docs_test.go`.
`deferredClaimsBySpec` has no v0.3.0 entry, and
`TestInterestingNowSpecUsesTheDisclosedCollapseForms` looks for the v0.2.0 RG-007
section in the active spec. Fix both, so the toolchain tests pass with v0.3.0
active and later tasks start from a passing gate. See `Release Readiness` in the
spec.

## Acceptance

- With v0.3.0 active, `go test ./internal/toolchain` passes.
- The v0.3.0 list drops `filtering`, `drilldown`, `drill-down`, and `drill down`,
  which this release adds. It keeps `search`, `clustering`, `inspect`, and the live
  and webhook claims, and adds `baseline` and `trend`.
- The RG-007 guard reads `specs/v0.2.0.md` whichever spec is active. Its expected
  forms do not change.
- The activation written by `taskrail spec activate v0.3.0` and these changes are in
  the same commit.
- `v0.3.0.md` has the status `In Progress`, and `specs/README.md` calls v0.3.0 the
  active contract.
- The commit this task starts from is recorded as the v0.3.0 base.

## Test Expectations

- The two existing tests are the regression tests. Show them failing with v0.3.0
  active before the change and passing after it.

## Verification Notes

- Record both runs and the full `task check` result.
- v0.3.0 base: `722eb00bc037f61daab20fddd185da4d3020a9ae`, the commit this task
  started from. It is also the v0.2.0 release candidate on `main`, not yet published.
- `task check` passes in full on the finished change, before the status update.

## Implementation Notes

- Files: `internal/toolchain/docs_test.go`, and `docs_fixture_test.go` only if a
  fixture depends on the list.
- Precondition: the maintainer explicitly approved activation, and v0.2.0 is
  published, skipped, or has its release commit recorded. Without both, stop. Then
  activation is this task's first step.
- While v0.2.0 is active `taskrail next` skips this task, so start it by ID.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
- 2026-12-24T13:34:46Z: v0.3.0 activated; with it active, TestInterestingNowSpecUsesTheDisclosedCollapseForms and TestDocumentationDescribesTheShippedSurface failed before the change (missing RG-007 boundary, no v0.3.0 deferred list) and pass after it.
- 2026-12-24T13:34:46Z: verification pass
