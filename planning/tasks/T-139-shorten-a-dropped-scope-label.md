---
id: T-139-shorten-a-dropped-scope-label
title: Shorten a dropped Scope's label in the coverage line
status: completed
priority: medium
spec_ref: specs/v0.3.0.md#scope-drilldown
dependencies:
    - T-138-audit-v0-3-0-release-readiness
updated_at: "2026-12-24T19:00:04Z"
---

# T-139-shorten-a-dropped-scope-label Shorten a dropped Scope's label in the coverage line

## Description

Fix one confirmed finding from adversarial QA round 1 of v0.3.0. FR-006 says that when
the filtered coverage line is too wide, "the Scope label shortens first through the
existing label rule, down to its token. The rest is then cut". `filterScopeLabel` in
`internal/tui/stream.go` gives a Scope that the selection dropped an unbounded budget,
because it has no token. A long label then hides the other conditions.

Reproduction: run `--org acme`, drill into
`acme/platform-services-monorepo-with-a-long-name`, press `c c c a p`, let a
re-expansion drop that repository, and set the width to 70. The line reads
`0 of 500 events · acme/platform-services-monorepo-with-a-long-name · …`.

## Acceptance

- A dropped Scope's label shortens through the existing label rule before any other
  condition is cut.
- A-009 still holds: the line still names the Scope. The label keeps a small minimum,
  because the payload rule alone can shrink to `…` or to nothing. The spec sets no
  number; record the chosen one and its reason here. Do not edit the spec.
- A label that already fits, a selected Scope's label, and the unfiltered Stream do not
  change.
- `docs/testing/v0.3.0-readiness.md` no longer says that this case is outside FR-006,
  and records it as a finding with its disposition.

## Test Expectations

- A test drops the drilled Scope by a refresh with category, actor, and pull request
  active, and fails without the fix. It covers widths on both sides of the complete
  label and of the minimum.

## Verification Notes

- `TestDroppedScopeCoverageShortensItsLabelFirst` failed at 137, 102, 101, and 70
  columns before the fix and passes after it. At 138 columns everything fits, and it
  passed before too.
- `TestRefreshUnderAFilter` expected the unshortened label at 40 columns. It now
  expects `acme/a…rc/**`.
- With 500 events at 70 columns the line reads
  `0 of 500 events · acme/p…-name · review · by alice · acme/platform-se…`.
- 11,200 renders of selected Scopes and unfiltered Stream are identical to `67e9a98`.
- `task check` passes. `task test:mutate BASE=67e9a98` killed both mutants.
- Evidence: finding 5 in `docs/testing/v0.3.0-readiness.md`.

## Implementation Notes

- The minimum is 12 cells, the narrowest column Rain gives a Scope when a page holds
  several. Two dropped Scopes with a similar start and end can shorten to the same
  text; every small minimum has that limit.
- No changelog entry: the filtered Stream is unreleased, so no release had the defect.
- 2026-12-24T19:00:04Z: verification pass
- 2026-12-24T19:00:04Z: Closed as finding 5 in docs/testing/v0.3.0-readiness.md
