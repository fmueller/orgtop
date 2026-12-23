---
id: T-134-narrow-stream-by-category-actor-and-pull-request
title: Narrow Stream by category, actor, and pull request
status: todo
priority: medium
spec_ref: specs/v0.3.0.md#stream-conditions
dependencies:
    - T-133-open-one-scope-s-events-from-overview-and-return
updated_at: "2026-12-23T19:31:47Z"
---

# T-134-narrow-stream-by-category-actor-and-pull-request Narrow Stream by category, actor, and pull request

## Description

Add the remaining filter conditions, each set with one key from the focused event.
Implements FR-005 and the matching parts of FR-004 and FR-006.

## Acceptance

- A-004, A-005, A-008, and the last sentence of A-006 hold, and A-009 with a category,
  actor, or pull-request condition.
- The coverage line names every active condition in the order and wording of the
  FR-006 example, and shortens the Scope label first.
- The Stream footer follows the FR-006 forms at 120, 80, and 40 columns.

## Test Expectations

- Domain tests per condition and combined, including actor letter case and the same
  pull-request number in two repositories.
- Model tests for toggling, `esc` order, focus retention, and keys pressed while
  detail, loading, error, Overview, or Rain is showing.
- An actor containing control characters is escaped in the coverage line.

## Verification Notes

- Record focused test output, `task check`, and captures of combined conditions at
  `100x24` and `40x10`.

## Implementation Notes

- Files: the domain filter, `internal/tui/stream.go`, `model.go`, `chrome.go`, and
  their tests.
- `p` already pauses Rain in `handleRainKey`. Keep the two bound to their views.
- If the release exceeds its appetite, the actor and pull-request conditions are the
  second cut. Category then ships alone.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
