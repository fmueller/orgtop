---
id: T-134-narrow-stream-by-category-actor-and-pull-request
title: Narrow Stream by category, actor, and pull request
status: completed
priority: medium
spec_ref: specs/v0.3.0.md#stream-conditions
dependencies:
    - T-133-open-one-scope-s-events-from-overview-and-return
updated_at: "2026-12-24T15:48:09Z"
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
- Red: with only the new filter fields declared, `go test ./internal/domain
  ./internal/tui` failed `TestStreamFilterCombinesConditions`,
  `TestConditionsCombineAndClear`, `TestCategoryStepsThroughEveryCategory`,
  `TestConditionKeysStayInTheirPlace`, `TestRefreshUnderConditions`,
  `TestCombinedCoverageShortensItsScopeFirst`, `TestCoverageEscapesTheActor`, and
  `TestFootersNameTheFilterKeys`. Green: both packages and `task check` pass.
- `task test:mutate BASE=9404f33`, before the review fixes, killed 20 mutants. One
  lived: `width >= 0` against `width > 0` in `coverage`, where a zero width draws
  nothing either way.
- Captures of the built program on live GitHub data, blank body lines removed. After
  `down`, `enter`, `c`, `c`, `c`, `a`, `p` at `100x24`:

  ```text
  OrgTop · STREAM* · POLLING · cli/cli, charmbracelet/bubbletea · updated 15:47:32
  2 of 200 events · R2 cli/cli · review · by Copilot · cli/cli #15436
    age  repository  category  scopes  actor · description
  ▸  1h  cli/cli     review    in R2   Copilot · reviewed #15436
     1h  cli/cli     review    in R2   Copilot · reviewed #15436
  1/2/3/tab switch · enter detail · c/a/p narrow · esc back · q quit
  ```

  The same state at `40x10`:

  ```text
  OrgTop · STREAM* · POLLING · 2 scopes
  2 of 200 events · R2 · review · by Copi…
    age  repo     type    scopes  detail
  ▸  1h  cli/cli  review  in R2   Copilot…
     1h  cli/cli  review  in R2   Copilot…
  enter detail · q quit
  ```
- Two existing expectations changed, both allowed by FR-001's item on the Overview and
  Stream footers. `TestFootersNameTheDrilldownKeys` is now
  `TestFootersNameTheFilterKeys` and expects the new Stream keys; its Overview strings
  did not change. `TestStreamAdvertisesItsDetailControls` renders the list at 120
  columns, because `up/down focus` no longer fits at 100.
- A Scope that an expansion dropped keeps its whole label, as decided in T-133, so on a
  narrow terminal it can push the other conditions off the coverage line.

## Implementation Notes

- Files: the domain filter, `internal/tui/stream.go`, `model.go`, `chrome.go`, and
  their tests.
- `p` already pauses Rain in `handleRainKey`. Keep the two bound to their views.
- If the release exceeds its appetite, the actor and pull-request conditions are the
  second cut. Category then ships alone.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
- 2026-12-24T15:48:09Z: verification pass
- 2026-12-24T15:48:09Z: c, a, and p narrow Stream by category, actor, and pull request, and one esc clears all three
