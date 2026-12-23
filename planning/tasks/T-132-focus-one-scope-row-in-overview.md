---
id: T-132-focus-one-scope-row-in-overview
title: Focus one Scope row in Overview
status: todo
priority: high
spec_ref: specs/v0.3.0.md#scope-drilldown
dependencies:
    - T-131-ready-the-documentation-guards-for-v0-3-0
updated_at: "2026-12-23T19:31:47Z"
---

# T-132-focus-one-scope-row-in-overview Focus one Scope row in Overview

## Description

Overview scrolls a window today and has no selected row. Add the focused row that
drilldown starts from. This task implements FR-002 and is useful alone: the marker
shows the user's place and keeps it when a refresh reorders the rows.

## Acceptance

- Every FR-002 bullet holds except following after a drilldown, and every A-003 case
  that does not press `enter`.
- The Overview footer names `up/down focus` instead of `up/down scroll`.
- Existing count layouts, label shortening, and header ranges still hold once the
  two-cell prefix is subtracted from the width.

## Test Expectations

- Movement and paging at both ends, with more Scopes than body rows.
- Refresh with untouched focus, with moved focus after a reorder, with a removed last
  row, a removed middle row, and an empty selection.
- The quiet-state line returns when the first Scope takes focus again.
- Marker at widths 1, 2, and 40, in UTF-8 and ASCII, and a quiet Overview with one
  body row.

## Verification Notes

- Record focused test output, `task check`, and a rendered `40x10` and `100x24`
  Overview.

## Implementation Notes

- Files: `internal/tui/overview.go`, `model.go` (`scroll`, `clampedViews`, `overflow`,
  `body`), `chrome.go` (footer), and their tests.
- Reuse `streamFocusPrefix` and the containment logic of `stream.contained`. Store the
  followed Scope as a `domain.ScopeIdentity`.
- `up`, `down`, and paging mutate focus only here; `enter` stays inert until the
  drilldown task.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
