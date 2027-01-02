---
id: T-133-open-one-scope-s-events-from-overview-and-return
title: Open one Scope's events from Overview and return
status: completed
priority: high
spec_ref: specs/v0.3.0.md#scope-drilldown
dependencies:
    - T-132-focus-one-scope-row-in-overview
updated_at: "2026-12-24T14:57:18Z"
---

# T-133-open-one-scope-s-events-from-overview-and-return Open one Scope's events from Overview and return

## Description

Complete the first slice. `enter` on the focused Overview row opens Stream with
only that Scope's events, the filter stays visible, and `esc` returns to the same
place. Implements FR-003 and the Scope parts of FR-004 and FR-006.

## Acceptance

- A-001, A-002, and A-007 hold, and A-009 for a Scope condition. A-006 holds except
  its last sentence. At 80 columns the filtered footer names `enter detail`, `esc
  back`, and `q quit`.
- The A-003 cases that press `enter` hold.
- The no-match state follows FR-006, including its precedence below loading and error.
- The Overview footer names `enter events`, and the filtered Stream footer names `esc
  back`, at the priorities FR-006 gives.
- With no filter, Stream output is byte-identical to v0.2.0 for the existing fixtures.

## Test Expectations

- Domain tests for the filter: member, unknown, not member, overlapping Scopes, and a
  Scope outside the selection.
- Drill down from untouched focus, reorder by refresh, then `esc`. Clear a Scope
  filter while an event other than the first is focused.
- Keys pressed while a refresh is pending still move focus and drill down (NFR-002).
- Model tests that send keys and refresh messages for each scenario, including
  drilldown while an event detail was left open in Stream.
- `STREAM*` and the coverage line at `40x10`, `20x3`, and body heights one and two.

## Verification Notes

- Record focused test output, `task check`, and a recording or captures of Overview,
  the filtered Stream, detail, and the return.
- The drilldown tests fail on `60f7454`, where `enter` does nothing in Overview, and
  pass on the change with `go test ./internal/domain ./internal/tui`. `task check`
  passes in full.
- Unfiltered Stream: 18,400 renders over five fixtures, four freshness states, both
  character sets, ten widths, seven heights, and eight key sequences are
  byte-identical to `2ac6073`, the last commit before v0.3.0 was activated.
- Terminal captures at `100x14`, without the empty body lines. Overview after `down`:

  ```text
  OrgTop · OVERVIEW · POLLING · PATH ?2 · acme/api, acme/web, acme/infra, acme/docs · updated 14:54:56
    R1 acme/api         9 activity · 6 PR events · 3 pushes
  ▸ R5 acme/web         5 activity · 3 PR events · 2 pushes
    P2 acme/api:src/**  4 activity · 2 unknown · 2 PR events · 2 pushes
    R4 acme/infra       3 activity · 2 PR events · 1 push
    R3 acme/docs        1 activity · 0 PR events · 1 push
  1 overview · 2 stream · 3 rain · tab switch · up/down focus · pgup/pgdn page · enter events · q quit
  ```

  After `enter`:

  ```text
  OrgTop · STREAM* · POLLING · PATH ?2 · acme/api, acme/web, acme/infra, acme/docs · updated 14:54:56
  5 of 18 events · R5 acme/web
    age  repository  category      scopes  actor · description
  ▸  4m  acme/web    push          in R5   bob · pushed 2 commits to main
    11m  acme/web    pull request  in R5   carol · opened #41
    18m  acme/web    review        in R5   alice · approved #42
    25m  acme/web    push          in R5   bob · pushed 2 commits to main
    32m  acme/web    pull request  in R5   carol · opened #44
  1/2/3/tab switch · up/down focus · pgup/pgdn page · enter detail · esc back · q quit
  ```

  After `down`, `enter`:

  ```text
  OrgTop · STREAM* · POLLING · PATH ?2 · acme/api, acme/web, acme/infra, acme/docs · updated 14:54:56
  Event: acme/web-1
  Time: 2026-12-24T14:43:56Z · 11m
  Repository: acme/web
  Category: pull request
  Actor: carol
  Entity: pull_request · #41
  Description: opened #41
  Member: R5 acme/web
  1 overview · 2 stream · 3 rain · tab switch · up/down scroll · pgup/pgdn page · esc back · q quit
  ```

  After `esc`, `esc` the screen is byte-identical to the first capture.
- One existing expectation changed: `TestFooterAdvertisesOnlyImplementedControls` now
  requires `enter events` and allows `enter`. FR-001's items on `enter` in Overview and
  on the footers allow it.
- The spec does not say how a dropped Scope's label shortens, because it has no token
  any more. It keeps its whole label, so A-009 holds on a narrow truncated Stream.

## Implementation Notes

- Files: a filter type in `internal/domain` beside `scoped_snapshot.go`;
  `internal/tui/stream.go`, `stream_detail.go`, `model.go`, `chrome.go`. Tests:
  `stream_test.go`, `stream_scope_test.go`, `stream_detail_test.go`, `model_test.go`,
  and `chrome_test.go`; read the parts that touch these keys.
- Stop when the listed scenarios pass. Implement only the Scope condition. If this
  needs a header change beyond the label, or a change to Rain, stop and report.
- Every Stream reader of `Scoped.StreamEvents()` must use the filtered list: render,
  `streamContentFor`, `openedDetail`, `followedDetail`, `detailContent`, and
  `Model.overflow`. A missed one is the likely bug.
- Contract delivered to the conditions task: one filter value that can grow further
  conditions, a function that applies it, one that renders its description, and one
  place that clears it when Stream is left.
- Keep the Scope itself in the condition, so its label survives a selection that drops
  it.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
- 2026-12-24T14:57:11Z: verification pass
- 2026-12-24T14:57:18Z: enter opens one Scope's events, esc returns to its Overview row, and leaving Stream clears the filter
