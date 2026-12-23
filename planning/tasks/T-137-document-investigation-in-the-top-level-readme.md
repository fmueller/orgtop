---
id: T-137-document-investigation-in-the-top-level-readme
title: Document investigation in the top-level README
status: todo
priority: medium
spec_ref: specs/v0.3.0.md#investigation-documentation-and-readiness
dependencies:
    - T-134-narrow-stream-by-category-actor-and-pull-request
    - T-135-describe-merged-pull-requests-as-merged
    - T-136-show-the-github-link-in-event-detail
updated_at: "2026-12-23T19:31:47Z"
---

# T-137-document-investigation-in-the-top-level-readme Document investigation in the top-level README

## Description

Own the top-level documentation for the release. Each feature task adds its own
changelog entry; this task makes README, the controls, and the changelog describe
one coherent feature. Implements FR-009.

## Acceptance

- Every FR-009 bullet holds.
- README's version line names v0.3.0 and links the v0.2.0 README only if that tag
  exists.
- `documentedControls` covers the new keys and the README checks pass.
- `specs/README.md` describes the v0.2.0 and v0.3.0 states truthfully.

## Test Expectations

- A documentation test scoped to README's `stream-controls` section, not the whole
  file, fails when `c`, `a`, `p`, Overview's `enter`, or the `esc` order is missing.
  `p`, `enter`, and `esc` already appear elsewhere in README.

## Verification Notes

- Run each documented key in the built program and record the result, plus `task
  check`.

## Implementation Notes

- Files: `README.md`, `CHANGELOG.md`, `specs/README.md`,
  `internal/toolchain/docs_test.go`, and `AGENTS.md` only if a statement is now wrong.
- README's `Activity views`, `Stream columns`, `Interesting Now`, and `Controls`
  sections are affected. Follow `docs/changelog.md` for entries.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
