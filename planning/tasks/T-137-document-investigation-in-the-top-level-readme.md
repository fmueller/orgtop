---
id: T-137-document-investigation-in-the-top-level-readme
title: Document investigation in the top-level README
status: completed
priority: medium
spec_ref: specs/v0.3.0.md#investigation-documentation-and-readiness
dependencies:
    - T-134-narrow-stream-by-category-actor-and-pull-request
    - T-136-show-the-github-link-in-event-detail
updated_at: "2026-12-24T16:58:41Z"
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
- The documentation test failed on the old README: `c` and `a` undocumented, and no
  Controls row stating Overview's `enter`, the `esc` order, `c`, `a`, or Stream's
  `p`. It passes on the new one, and failed again when each was removed or the
  `esc` order was temporarily reversed.
- Keys run on 2026-12-24 in `cmd/orgtop` against live public repositories (L) and
  in the same UI over invented data (D). Each did what README says:

  | Key | Result |
  |---|---|
  | `1` / `2` / `3`, `tab` | L, D: opened each view; leaving a filtered Stream cleared its filter |
  | `up` / `down`, `pgup` / `pgdown` | L, D: moved Overview's focus by one Scope and by a page; the same in Stream; scrolled event detail |
  | `enter` | L: `100 of 200 events · R1 cli/cli` from a row reading 100 activity; event detail from Stream |
  | `esc` | D: closed detail, then cleared `review` and `by omar` together, then returned to the same Overview row |
  | `c` | D: stepped through five categories and back to all; no change in event detail |
  | `a` | D: 8 to 4 events, `by omar` |
  | `p` | D: 4 to 2 events, `acme/web #877`, and back. L: nothing on an event without a pull request; paused and resumed Rain |
  | `-` / `+`, `[` / `]` | L: 24h, 7d, 24h, 6h; second page of Scope columns and back |
  | `q`, `ctrl+c` | L, D: quit |

- At 60 columns and below a filtered Stream's footer reads `enter detail · q quit`;
  from 70 it includes `esc back`. At 40 columns the link in event detail wrapped.
- `overview.png`, `stream.png`, and the new `stream-filtered.png` were inspected
  alone and in the rendered README. Rain looks as it did, so `rain.png` stays.
- `v0.2.0` has no tag on origin, so README does not link its README.
  `specs/README.md` and `AGENTS.md` were already true and did not change.

## Implementation Notes

- Files: `README.md`, `CHANGELOG.md`, `specs/README.md`,
  `internal/toolchain/docs_test.go`, and `AGENTS.md` only if a statement is now wrong.
- README's `Activity views`, `Stream columns`, `Interesting Now`, and `Controls`
  sections are affected. Follow `docs/changelog.md` for entries.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
- 2026-12-24T16:58:41Z: verification pass
- 2026-12-24T16:58:41Z: README, screenshots, and documentation checks cover v0.3.0 investigation
