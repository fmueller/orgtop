---
id: T-138-audit-v0-3-0-release-readiness
title: Audit v0.3.0 release readiness
status: completed
priority: medium
spec_ref: specs/v0.3.0.md#investigation-documentation-and-readiness
dependencies:
    - T-137-document-investigation-in-the-top-level-readme
updated_at: "2026-12-24T17:27:19Z"
---

# T-138-audit-v0-3-0-release-readiness Audit v0.3.0 release readiness

## Description

Check the whole release against its contract. This task gathers evidence and
reports findings. It does not tag, publish, or change behavior.

## Acceptance

- `docs/testing/v0.3.0-readiness.md` maps A-001 to A-013 and NFR-001 to NFR-003 to a
  test, code reference, or recorded run, each with its result and the audited commit.
- A-012 is shown by the diff of existing tests since the v0.3.0 base: each changed
  expectation names the FR-001 item or guard that allows it. The base is the commit
  the first task recorded.
- The A-013 comparison lists every difference found between the documents and the
  built program.
- The task completes only when no finding is open. For a behavior defect, block this
  task, fix the defect in a follow-up task, unblock, and rerun the affected evidence.

## Test Expectations

- No new product tests. A gap in evidence is a finding.

## Verification Notes

- Run one end-to-end session in the built program against a public repository: drill
  down, narrow, open detail, return, and leave through Rain.
- Record `task check`, `task build:cross`, `task run:smoke`, `task release:check`, and
  `task test:mutate BASE=<v0.3.0 base>`.
- Evidence: `docs/testing/v0.3.0-readiness.md`, audited at `cf531a7`. No behavior
  defect. Four findings, all closed: a missing changelog entry, fixed in `c99b789`; a
  gap in the marker tests, covered by a recorded run; and two README differences that
  independent QA found at `c99b789`, fixed after it.

## Implementation Notes

- The live session needs a GitHub token with public read access. Without one, record
  the check as not run and leave this task open.
- Follow the format of `docs/testing/v0.2.0-readiness.md`, without its length.
- Tagging v0.3.0 needs the maintainer's separate approval, after v0.2.0 is published
  or skipped.
- Required reading: `AGENTS.md`, the spec sections named here, and the files named
  here. Read `specs/v0.2.0.md` only at the sections a test or comment cites.
- 2026-12-24T17:27:19Z: verification pass
- 2026-12-24T17:27:19Z: v0.3.0 readiness recorded in docs/testing/v0.3.0-readiness.md; no open finding
