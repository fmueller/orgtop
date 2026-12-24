# OrgTop

[![CI](https://github.com/fmueller/orgtop/actions/workflows/ci.yml/badge.svg)](https://github.com/fmueller/orgtop/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/fmueller/orgtop)](https://github.com/fmueller/orgtop/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/fmueller/orgtop)](go.mod)
[![License](https://img.shields.io/badge/license-Apache%202.0-blue)](LICENSE)

**`top` for your engineering organization.** See pushes, pull requests, reviews,
and comments across the GitHub repositories you care about, in one terminal
window.

![Stream view listing recent events from four example repositories, newest first](docs/images/stream.png)

- Watch single repositories, a whole organization, or only some paths of a
  monorepo.
- Go from a count to the events behind it, then narrow them by category, actor,
  or pull request.
- Use the GitHub credential you already have. OrgTop never stores it.
- Look without risk. OrgTop only reads from GitHub and sends no telemetry.

This README documents v0.3.0. For v0.1.0, see the
[versioned README](https://github.com/fmueller/orgtop/blob/v0.1.0/README.md).

## Installation

**Homebrew** (macOS and Linux):

```bash
brew install fmueller/tap/orgtop
```

**GitHub CLI extension** (Linux, macOS, and Windows). Run it as `gh orgtop`
instead of `orgtop`:

```bash
gh extension install fmueller/gh-orgtop
```

**Download**: get the archive for your platform from the
[latest release](https://github.com/fmueller/orgtop/releases/latest), extract
it, and put `orgtop` on your `PATH`. Linux, macOS, and Windows are available for
amd64 and arm64.

**Go**:

```bash
go install github.com/fmueller/orgtop/cmd/orgtop@latest
```

The first three install the same executable. A `go install` build reports `dev`
as its version. To check a download, see [Verifying a download](#verifying-a-download).

## Authentication

If you use the GitHub CLI and are signed in, there is nothing to set up. OrgTop
takes the first credential it finds:

1. `GH_TOKEN`
2. `GITHUB_TOKEN`
3. `gh auth token --hostname github.com`

Without one, OrgTop exits and asks you to set `GH_TOKEN` or run `gh auth login`.
The token needs read access to the repositories you select. It never appears in
output, errors, or views.

## Quick start

```bash
# A few repositories
orgtop --repo acme/backend --repo acme/frontend

# Only the changes under one path
orgtop --path 'acme/backend:src/**'

# A whole organization
orgtop --org acme
```

Press `1`, `2`, or `3` to change views and `q` to quit. Quote patterns so your
shell passes them through unchanged.

<!-- docs:view-selection -->
## Views

OrgTop has three primary views. Each works on the same selection of Scopes: a
Scope is a whole repository or some paths within one.

**Overview** (`1`) shows how much happened in each Scope. Move to a Scope with
`up` and `down`, then press `enter` to read the events behind its counts.

![Overview view with a focus marker on the first Scope and activity, pull-request event, and push counts per Scope](docs/images/overview.png)

**Stream** (`2`) lists single events, newest first. Press `enter`
for local event detail and `esc` to go back. The detail of a push, pull request,
review, or comment shows its GitHub link.

To shorten the list, move to an event and press `a` to keep only its actor's
events or `p` to keep only its pull request. `c` steps through the categories.
The header then says `STREAM*`, and the line below it names what you see. Press
`esc` to undo.

![Stream view filtered to one pull request in acme/platform, showing 3 of 24 events](docs/images/stream-filtered.png)

**Rain** (`3`) is an ambient display to leave open: each event falls through the
column of its Scope and fades as it ages. Below it, `Interesting Now` lists a
sample of the last 15 minutes.

![Rain view with one column per Scope and the Interesting Now strip below](docs/images/rain.png)

<!-- docs:stream-controls -->
## Controls

| Key | Action |
|---|---|
| `1` / `2` / `3` | Open Overview, Stream, or Rain |
| `tab` | Go to the next view |
| `up` / `down` | Overview: move the focus one Scope. Stream: move the focus one event. Event detail: scroll one line |
| `pgup` / `pgdown` | The same, one page at a time |
| `enter` | Overview: open the focused Scope's events in Stream. Stream: open detail for the focused event |
| `esc` | Stream: undo one step. Close event detail, then clear category, actor, and pull request together, then return to Overview if you opened a Scope there |
| `c` | Stream: step the category through push, pull request, review, comment, other, and all |
| `a` | Stream: keep only the focused event's actor. Press again to clear |
| `p` | Stream: keep only the focused event's pull request. Press again to clear. Rain: pause or resume the motion while OrgTop keeps refreshing |
| `-` / `+` | Rain: choose a shorter or longer time window |
| `[` / `]` | Rain: show the previous or next page of Scope columns |
| `q` / `ctrl+c` | Quit |

A visible focus marker shows the focused Scope in Overview and the focused event
in Stream. It is `▸`, or `>` in a terminal without UTF-8. In the footer,
`enter detail` opens event detail, and from there `esc back`
returns to that event and its viewport. In Overview and Stream, a narrow footer
drops other hints first and keeps `enter events`, `enter detail`, or, in event
detail, `esc back` beside `q quit`. When that does not fit either, as in Overview
and the Stream list at 20 columns, only `q quit` remains. The keys still work
without their hints. For the filter that `enter`, `c`, `a`, and `p` set, see
[Stream filter](#stream-filter).

## What to expect

- **It polls.** OrgTop refreshes about once a minute, so the header always says
  `POLLING`. See [Polling, not live](#polling-not-live).
- **It shows recent activity, not history.** Each refresh reads the newest 100
  events per repository and keeps the newest 500 overall. In a busy repository
  that may cover only a few hours. Filtering Stream narrows these events and
  never fetches older ones.
- **It has a limit.** One launch covers up to 20 repositories. A larger
  organization is cut to fit, and the header says so.

## Troubleshooting

| You see | What it means | What to do |
|---|---|---|
| OrgTop exits and names `GH_TOKEN` | It found no GitHub credential | Set `GH_TOKEN` or run `gh auth login` |
| `ERROR` | No refresh has worked yet; the cause is beside it | Check the repository name, your access, and your connection |
| `STALE` | The last refresh failed, and you see the one before | Wait for the next refresh, or check the cause beside it |
| `SELECTION STALE` | OrgTop could not update the organization's repository list | Nothing; it keeps the last list and tries again |
| `RATE LIMITED` | GitHub's request limit is reached | Wait until the time shown, or select fewer repositories |
| `STREAM*`, with fewer events than you expect or `No matching events` | Stream is filtered; the line below the header names the filter | Press `esc` until the `*` is gone, even if a narrow footer does not show `esc back` |
| `PATH ?` or `U unknown` | OrgTop could not tell yet whether some events touch your paths | Often clears on a later refresh; see [GitHub requests](#github-requests-and-rate-limits) |
| `CACHE DEGRADED` | The local cache is unusable, so OrgTop asks GitHub instead | If it stays, update OrgTop or run `orgtop --reset-cache` |
| `TRUNCATED` | There were more than 500 recent events | Select fewer repositories to see further back |
| A repository of your organization is missing | Archived repositories and forks are left out, or the limit of 20 was reached | Add `--include-archived` or `--include-forks`, or name it with `--repo` |

Still stuck? [Open an issue](https://github.com/fmueller/orgtop/issues) with the
output of `orgtop --version` and what the header shows. Leave out tokens and the
names of private repositories.

## Reference

### Command line

```bash
orgtop --repo OWNER/REPOSITORY [--repo OWNER/REPOSITORY ...] [--path (PATTERN | OWNER/REPOSITORY:PATTERN) ...] [--no-cache]
orgtop --path OWNER/REPOSITORY:PATTERN [--path OWNER/REPOSITORY:PATTERN ...] [--repo OWNER/REPOSITORY ...] [--no-cache]
orgtop (--org ORGANIZATION | --repo 'ORGANIZATION/*') [...] [--repo OWNER/REPOSITORY ...] [--path OWNER/REPOSITORY:PATTERN ...] [--include-archived] [--include-forks] [--no-cache]
orgtop (--org ORGANIZATION | --repo 'ORGANIZATION/*') [...] --repo OWNER/REPOSITORY [--repo OWNER/REPOSITORY ...] --path PATTERN [--path PATTERN ...] [--path OWNER/REPOSITORY:PATTERN ...] [--include-archived] [--include-forks] [--no-cache]
orgtop --reset-cache
orgtop --version
```

Every exact repository is named `owner/repository`. A launch without a selection,
with a malformed identifier, or with unsupported glob syntax in an exact
repository name exits before the terminal UI with usage and a concise cause, and
makes no network request.

Value flags accept both `--flag VALUE` and `--flag=VALUE`. Boolean controls accept
only their bare form: assignments such as `--no-cache=false` or
`--reset-cache=true` exit with usage status 2 before cache or launch work.
Bare help and version requests still take precedence over invalid input.

`--version` (or `-v`) prints the release version on stdout and exits, and
`--help` (or `-h`) prints usage and exits. Neither needs a `--repo` selection or
a credential, and neither makes a network request, so a downloaded binary can be
identified before it is configured. These requests also win over invalid arguments
and `--reset-cache`, without opening or resetting the cache. A string consumed as
a `--repo`, `--path`, or `--org` value is not an informational request, and `--`
ends flag input.

```console
$ orgtop --version
orgtop <version>
```

<!-- docs:organization-selection -->
### Organization selection

Use `--org ORGANIZATION` or the `--repo 'ORGANIZATION/*'` alias to select an
organization's eligible repositories without naming each one. Exact repository,
qualified path, and organization selections may be mixed:

```bash
orgtop --org acme --repo other/api --path 'other/api:src/**'
```

`--include-archived` and `--include-forks` widen every organization selector;
they do not change exact repository or path Scopes. A selection accepts at most
20 distinct repositories and 100 total Scopes. Exact selections keep capacity
first; organization expansion truncates deterministically when the remaining
capacity is exhausted, reports omitted eligible repositories (and when
applicable that more may remain), and does not present the retained subset as the
whole organization.

### Path patterns

`--path` narrows a selection to the files an event changed. A bare pattern
filters every `--repo` selection, so the repositories become filtered selections
rather than whole-repository selections:

```bash
orgtop --repo acme/backend --repo acme/frontend --path 'src/**' --path 'docs/**'
```

A qualified `OWNER/REPOSITORY:PATTERN` pattern names its own repository and
needs no `--repo`, and both forms may be mixed:

```bash
orgtop --repo acme/backend --path 'acme/frontend:src/**'
```

A pattern is `/`-separated on every platform, matches case-sensitively, uses `*`
within one segment and `**` as a complete recursive segment, and escapes a
literal `*`, `:`, or `\` with a backslash. Patterns are inclusive only; quote
them so the shell passes them through unchanged.

<!-- docs:path-diagnostics -->
### Invalid path diagnostics

A rejected `--path` value reports one cause. A rejected pattern reports it with
a zero-based UTF-8 byte offset counted from the pattern the diagnostic quotes
rather than from the whole value: in a qualified `OWNER/REPOSITORY:PATTERN`
value the pattern begins at byte 0, and a bare value is its own pattern. The
repository prefix of a qualified value is validated before the pattern, so a
malformed prefix is reported even when the pattern is invalid too; that
diagnostic quotes the prefix and carries no byte offset.

| Value | Diagnostic |
|---|---|
| `--path 'acme/api:'` | `--path: invalid path pattern "" at byte 0: empty pattern` |
| `--path 'acme/api:/src'` | `--path: invalid path pattern "/src" at byte 0: empty segment` |
| `--path 'acme/api:src//api'` | `--path: invalid path pattern "src//api" at byte 4: empty segment` |
| `--path 'acme/api:src/'` | `--path: invalid path pattern "src/" at byte 3: empty segment` |
| `--path '/src'` | `--path: invalid path pattern "/src" at byte 0: empty segment` |
| `--path 'acme/*:src//x'` | `--path: invalid repository identifier "acme/*": repository contains an unsupported character "*"` |

<!-- docs:overview-counts -->
### Overview counts

Overview counts events in the retained snapshot: at most the newest 100 events
per repository and the newest 500 unique events overall. It is not a
complete history, a rate, or a total for a fixed period.

| Count | Narrow | Meaning |
|---|---|---|
| `activity` | `act` | Events confirmed to belong to the Scope |
| `PR events` | `PR evts` | Pull-request events, reviews, and pull-request comments, each counted on its own. This is not a count of distinct, open, or waiting pull requests |
| `pushes` | `push` | Pushes |
| `current PR evidence` | `cur PR~` or `PR~` | The part of `activity` matched to a path through the files an open pull request changes now, which may differ from its files at the time of the event |
| `unknown` | `unk` | Events that may belong to the path, but whose changed files OrgTop could not read. `activity` is then a lower bound |

A Scope without events says `No activity in retained snapshot`. When some events
are undecided it says `No confirmed activity · U unknown` instead, because the
Scope may not be quiet.

<!-- docs:stream-columns -->
### Stream columns

Stream lists events newest first under a heading row that stays on screen while
the list scrolls. A narrow terminal shortens the headings and the category
names, so both spellings are listed:

| Column | Narrow | Meaning |
|---|---|---|
| `age` | `age` | How long before the last successful refresh the event happened |
| `repository` | `repo` | The repository the event belongs to |
| `category` | `type` | The event category as text: `push`, `pull request`, `review`, `comment`, or `other`; a narrow terminal shortens `pull request` to `pull` and keeps the rest |
| `scopes` | `scopes` | Which selected Scopes the event belongs to, by their `R1`/`P2` tokens: `in` lists the confirmed members, `unresolved` lists the path Scopes whose membership stayed undecided, `~` marks a member proven from an open pull request's current files |
| `actor · description` | `detail` | Who acted, and a concise description of what the event did |

Times are ages, not clock times. A row reading `3d` is the event's
age at the last successful refresh the header reports, so it stays put while a
later failed refresh leaves the header `STALE`.

An event no selected Scope confirmed and no path Scope left undecided keeps no
row. A narrow terminal shortens the Scope column to the counts it cannot spell
in full, so no membership disappears without being counted.

Above the headings an unfiltered Stream says how many retained events it is
showing. When OrgTop discarded older events to keep the newest 500 overall, it
says that too. It does not tell you when a repository had more than the newest
100 events a refresh reads. Content too wide for the terminal ends in `…`,
marking that row as shortened rather than complete.

### Stream filter

A filter combines up to four conditions: one Scope, one category, one actor, and
one pull request. Stream lists the events that match all of them. While a filter
is active, the header says `STREAM*` and the line above the headings names it:

```text
12 of 180 events · P2 acme/api:src/** · review · by alice · acme/api #42
```

Here 12 events match, and Stream lists 180 without the filter.

- **Scope** comes from `enter` in Overview. The list holds the Scope's
  `activity` and its `unknown` events, so its length is the sum of both counts.
- **Category** comes from `c`. `comment` holds only comments on pull requests; a
  comment on an issue is under `other`.
- **Actor** comes from `a` and ignores letter case.
- **Pull request** comes from `p` and matches both the repository and the number.
  `p` does nothing on an event without a pull request, such as a push.

`c`, `a`, and `p` work in the list, not in event detail. The filter stays while
OrgTop refreshes, and `1`, `3`, or `tab` clears it by leaving Stream.

A filter only narrows the retained snapshot. It never fetches older events, so
`No matching events in retained snapshot` does not mean that nothing happened on
GitHub.

### Event links

Event detail shows a `Link` for a pull-request event, a review, a push, and a
comment on a pull request or issue. It leads to the pull request, issue, or pushed
commit, not to the single review or comment. Other events have no link, and
neither does one without a usable number or commit.

The link is plain text; OrgTop does not open a browser. On a narrow terminal a
long link wraps onto the next line, so copy all of it or widen the window.

<!-- docs:rain-windows -->
### Rain windows

Rain draws one column per selected Scope and keeps an event in the field while
it is inside the selected recency window. `-` selects the next shorter window
and `+` the next longer one; neither wraps at its end. The context line under
the field states the selection as `window 24h`.

When path membership is unresolved, Rain replaces `No recent activity in retained
snapshot` with `No confirmed activity · U unknown`. As in the `PATH ?` badge,
`U` counts unresolved path memberships across the retained snapshot, regardless
of the window.

| Window | Keeps an event for |
|---|---|
| `15m` | 15 minutes |
| `30m` | 30 minutes |
| `60m` | 60 minutes |
| `6h` | 6 hours |
| `24h` | 24 hours |
| `7d` | 7 days |
| `available` | As long as the last refresh still returned it |

A session defaults to `24h`, so a quiet repository still has an ambient field.
Each finite window drops an event the moment it reaches that age.

`available` is not a longer window but the absence of one: it shows every
event in the bounded snapshot the last refresh returned, whatever its age. The
source fetches at most its newest 100 events per repository and the application
retains at most the newest 500 unique events globally; this is not complete repository history,
and a response page is not treated as proof that older
source activity is absent. A window change and `available` alike filter only
what has already been fetched, so a `24h` or `7d` window does not guarantee
coverage of that whole duration and neither asks GitHub for more.

How old an event looks is separate from how long it is kept. An event past 60
minutes is drawn at the faintest emphasis but stays in the field under `6h`,
`24h`, `7d`, and `available`; only the selected window removes it. A terminal
without distinct intensity is given the same information as text, as
`recency: 1 new · 1 recent · 1 aging · 1 old`.

The separate `Interesting Now` strip samples the last 15 minutes as a
Scope-fair recent-event sample, not an importance ranking. Its fixed 15-minute
window is independent of Rain's selected window and its `-`/`+` controls.

<!-- docs:rain-membership -->
### Rain columns and pause

Rain draws one column per visible Scope, and repository and path Scopes use the
same column model. An event that belongs to several visible Scopes is drawn in
every matching Scope column rather than being assigned to one of them; it stays
one normalized event, and each drawn copy counts against that column's capacity
and the field's global bound. `[` and `]` page through the Scope columns a
narrow terminal cannot show at once, and the context line accounts for the
columns and items a width is holding back.

`p` pauses and resumes Rain motion. A pause freezes movement, ageing, and window
expiry in the field; it does not stop polling, so refreshes continue behind it.
Events that arrive while Rain is paused are queued in a deterministic order
inside the same bounds and are admitted fairly when motion resumes. Ages
elsewhere — the header's freshness, Stream's rows, and the `Interesting Now`
strip — keep advancing while Rain is paused.

### Interesting Now

Rain's `Interesting Now` strip is a bounded Scope-fair recent-event sample from
the last 15 minutes (`0 <= age < 15m`). It is direct recent activity, not an
importance ranking, anomaly signal, or complete-history feed. Its wide title
states `Interesting Now (last 15m)` and accounts for shown, retained-hidden, and
capacity-omitted entries. At narrower widths it uses `I15m:` forms; a collapsed
strip uses `q I15+` when entries are hidden or omitted, and `2` opens Stream where
every retained eligible event remains reachable.

### Polling, not live

OrgTop reads GitHub's repository events endpoint on an interval and honours the
poll delay GitHub advertises, with a 60-second floor. The header therefore shows
a constant `POLLING` label: data is as recent as the last completed refresh and
is not live. GitHub's events endpoint is itself cached and near-current rather
than instantaneous, so a very fresh event can take a moment to appear.

A refresh is atomic across the whole selection. The header carries a separate
freshness marker beside `POLLING`:

| Marker | Meaning |
|---|---|
| `LOADING` | The first refresh has not completed yet. |
| *(none)* | The shown snapshot is the latest complete success. |
| `ERROR` | No refresh has ever succeeded; the cause is shown. |
| `STALE` | A later refresh failed; the last successful snapshot stays visible with its last-success time and the cause. |

<!-- docs:github-requests -->
### GitHub requests and rate limits

An authenticated token gets 5000 GitHub REST requests per hour. OrgTop spends
one request per selected repository per refresh, so a selection stays well
inside the budget at the 60-second poll floor; a very large selection is bounded
by that hourly limit rather than by OrgTop.

Changed-file enrichment can spend more. When a path Scope needs evidence an
event does not carry, OrgTop asks GitHub for that entity's changed files, up to
at most 20 changed-file requests per refresh; expanding an organization
selector spends up to five more. Work is deduplicated per entity, so adding
path Scopes over the same repositories costs no extra lookup, and a cache hit
costs none at all.

When the hourly limit is exhausted, the header shows `RATE LIMITED` with the
retry time GitHub instructed, the interface stays responsive, and the last
successful snapshot stays visible. Path membership that could not be decided
stays unknown: it is counted as `U unknown` and shown as `PATH ?` in the header,
and is never guessed into a member or a non-member. `CACHE DEGRADED` marks a
refresh that had to work without the cache, and `TRUNCATED` marks a selection
whose retained snapshot dropped older events at its bound. A narrow header that
cannot fit every badge ends in a `status` count of the ones it held back rather
than dropping them.

<!-- docs:enrichment-cache -->
### Enrichment cache

Deciding whether an event changed a selected path needs that event's changed
files. OrgTop reuses that evidence from a local SQLite database rather than
asking GitHub for it again.

The cache lives in the fixed `orgtop` directory beneath the user cache directory
your platform reports (`~/.cache/orgtop` on Linux, `~/Library/Caches/orgtop` on
macOS, `%LocalAppData%\orgtop` on Windows). It holds `enrichment-v1.db` beside
its `enrichment-v1.lock` maintenance lock. There is no path override. On POSIX
systems the directory is created mode `0700` and its files mode `0600`.

It stores only immutable changed-file evidence and the facts that validate it:
no credential, no authorization or response header, no raw GitHub payload, no
rendered screen, and no Scope or event identity. A denied, rate-limited, failed,
or canceled lookup is never stored as evidence of absence.

A record stays usable for 30 days from the moment it was acquired; reuse never
extends that. The database is bounded at 10,000 evidence records, 250,000 stored
paths, and 128 MiB of files on disk. Reaching a bound, or finding expired
records, requests cleanup: a refresh removes at most one bounded batch — invalid
records first, then expired ones, then the least recently used — so cleanup
never pauses the interface while it converges toward its retained targets.

The cache is disposable. `--no-cache` runs one process without opening, reading,
or writing it at all, and `--reset-cache` removes OrgTop's own database and its
sidecars, touching no credential and no unrelated file. Removing it costs
GitHub requests on the next refresh; it never changes which files a Scope
matches. A cache that is missing, busy, unwritable, over its ceiling, or written
by another version is bypassed rather than repaired in place: the refresh reads
from GitHub instead and the header shows `CACHE DEGRADED`, and a database from
another version asks you to update OrgTop or run `--reset-cache`.

### Verifying a download

Homebrew, the GitHub CLI extension, and the archives ship the same executable,
byte for byte. Every release publishes `checksums.txt` and a
`provenance.intoto.jsonl` bundle of GitHub build attestations covering all
twelve artifacts:

```bash
sha256sum --check --ignore-missing checksums.txt
gh attestation verify orgtop_<version>_<os>_<arch>.tar.gz --repo fmueller/orgtop
```

`fmueller/orgtop` is the only publisher. The `gh-` repository name and the
`gh-extension` topic are GitHub CLI discovery metadata, not an endorsement, and
Homebrew trusts the tap and the formula hash rather than attesting the bytes
itself; the checksum and the attestation above are the verification routes.

## Contributing

Bug reports and pull requests are welcome. [CONTRIBUTING.md](CONTRIBUTING.md)
covers the setup, the checks to run (`task check`), and the commit rules.
[`AGENTS.md`](AGENTS.md) is the guide for coding agents, and
[`CHANGELOG.md`](CHANGELOG.md) lists what changed in each release.

## License

OrgTop is licensed under the Apache License 2.0. See [`LICENSE`](LICENSE).
