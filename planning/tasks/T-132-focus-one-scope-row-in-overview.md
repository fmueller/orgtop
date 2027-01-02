---
id: T-132-focus-one-scope-row-in-overview
title: Focus one Scope row in Overview
status: completed
priority: high
spec_ref: specs/v0.3.0.md#scope-drilldown
dependencies:
    - T-131-ready-the-documentation-guards-for-v0-3-0
updated_at: "2026-12-24T14:20:03Z"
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
- The focus tests fail on `4c09f12`, which draws no marker, and pass on the change with
  `go test ./internal/tui ./cmd/orgtop`. `task check` passes in full.
- `40x10`, after `down`:

  ```text
  OVERVIEW · POLLING · PATH ?4 · 4 scopes
    R1  6 act · 0 PR evts · 6 push
  ▸ P3  3 act · 2 unk · 0 PR evts · 3 push
    P2  1 act · 2 unk · 0 PR evts · 1 push
    R4  No activity in retained snapshot

  1/2/3/tab switch · q quit
  ```

- `100x24`, after `down`, without the empty body lines:

  ```text
  OrgTop · OVERVIEW · POLLING · PATH ?4 · acme/web, acme/api
    R1 acme/api          6 activity · 0 PR events · 6 pushes
  ▸ P3 acme/api:src/**   3 activity · 2 unknown · 0 PR events · 3 pushes
    P2 acme/api:docs/**  1 activity · 2 unknown · 0 PR events · 1 push
    R4 acme/web          No activity in retained snapshot

  1 overview · 2 stream · 3 rain · tab switch · up/down focus · pgup/pgdn page · q quit
  ```

- Changed test expectations follow from FR-001's first item (focus keys, two-cell
  prefix) or its footer item.
- At 40 columns the prefix could cut `P10` to `P1` or hide the counts. Overview now
  keeps the token and cuts the end of the counts. The spec does not say what happens
  to focus after an empty selection; it keeps its Scope for the next one.

## Implementation Notes

- Files: `internal/tui/overview.go`, `model.go` (`scroll`, `clampedViews`, `overflow`,
  `body`), `chrome.go` (footer), and their tests.
- Reuse `streamFocusPrefix` and the containment logic of `stream.contained`. Store the
  followed Scope as a `domain.ScopeIdentity`.
- `up`, `down`, and paging mutate focus only here; `enter` stays inert until the
  drilldown task.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
- 2026-12-24T14:20:03Z: verification pass
- 2026-12-24T14:20:03Z: Overview marks, moves, and follows one focused Scope row; enter stays inert until T-133
