package toolchain

import (
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/fmueller/orgtop/internal/cache"
	"github.com/fmueller/orgtop/internal/cli"
	"github.com/fmueller/orgtop/internal/domain"
	"github.com/fmueller/orgtop/internal/enrichment"
)

// documentSet is the documentation FR-011 and FR-012 govern, keyed by the
// repository-relative path of each document. User-facing claims stay scoped to
// README.md; contributor-facing claims are satisfied by any document in the set,
// so material can live with the audience that reads it.
type documentSet map[string]string

// userDocument is the document a user reads before running the binary. Claims
// about invocation, credentials, polling, controls, Stream columns, and the
// version and help flags are checked against it alone.
const userDocument = "README.md"

// documentPaths are the documents the checks resolve over.
var documentPaths = []string{userDocument, "CONTRIBUTING.md"}

// stateFile carries the active spec version the deferred-capability list is
// keyed to. It is Taskrail-managed state, not prose, so reading the version from
// it keeps the list a function of the release being built.
var stateFile = filepath.Join(repoRoot, "planning", "STATE.md")

// activeSpecVersionPattern matches the active spec version in STATE.md's
// frontmatter.
var activeSpecVersionPattern = regexp.MustCompile(`(?m)^active_spec_version:\s*"?([^"\s]+)"?\s*$`)

// deferredClaimsBySpec are the capabilities each spec version does not ship. The
// documentation must not promise one of them under the spec that defers it.
// Every entry is keyed to a spec version rather than being a constant, because a
// deny list outlives its release otherwise: v0.1.0 defers Rain, v0.2.0 ships it
// as a primary view (FR-008). Add a key when a spec version becomes active, and
// review the entries it inherits while doing so. Each spelling a capability is
// written in is listed on its own, because the match is word-bounded: to a
// reader "drilldown", "drill-down", and "drill down" are one promise, but
// `\bdrilldown\b` matches none of the others. Listing them explicitly fails
// loudly when a new spelling matters, where normalizing hyphens and spaces out
// of both documents and claims would also rewrite the text the failure quotes.
var deferredClaimsBySpec = map[string][]string{
	"v0.1.0": {
		"filtering", "search", "clustering", "inspect", "rain",
		"drilldown", "drill-down", "drill down",
		"live activity", "realtime", "real time", "real-time", "webhook",
	},
	"v0.2.0": {
		"filtering", "search", "clustering", "inspect",
		"drilldown", "drill-down", "drill down",
		"live activity", "realtime", "real time", "real-time", "webhook",
	},
	"v0.3.0": {
		"search", "clustering", "inspect",
		"baseline", "baselines", "trend", "trends",
		"live activity", "realtime", "real time", "real-time", "webhook",
	},
}

// documentedControls are the key bindings the footer advertises, scrolling
// included. Documentation that stops naming one of them misdescribes the shipped
// shell to the operator who reads it.
var documentedControls = []string{
	"`1`", "`2`", "`3`", "`tab`", "`up`", "`down`", "`pgup`", "`pgdown`",
	"`enter`", "`esc`", "`c`", "`a`",
	"`-`", "`+`", "`p`", "`[`", "`]`", "`q`", "`ctrl+c`",
}

// viewSelectionSectionID marks the section that introduces the primary views.
const viewSelectionSectionID = "view-selection"

// overviewCountsSectionID marks the section that explains Overview's event and
// current-PR evidence labels and the bounded snapshot they describe.
const overviewCountsSectionID = "overview-counts"

// organizationSelectionSectionID marks the section that documents organization
// selectors, their composition with exact selections, and their capacities.
const organizationSelectionSectionID = "organization-selection"

// streamControlsSectionID marks the section that documents Stream focus and its
// local detail controls.
const streamControlsSectionID = "stream-controls"

// documentedInvestigationControls are the keys that open, narrow, and leave a
// Stream filter, each with what its Controls row states, in order. A key alone
// proves little: `p` also pauses Rain, and `enter` and `esc` also serve event
// detail. The `esc` claims are the order in which it undoes steps.
var documentedInvestigationControls = []struct {
	key    string
	claims []string
}{
	{"`enter`", []string{"Overview: open", "Stream: open"}},
	{"`esc`", []string{"event detail", "category, actor, and pull request", "Overview"}},
	{"`c`", []string{"Stream:", "category"}},
	{"`a`", []string{"Stream:", "actor"}},
	{"`p`", []string{"Stream:", "pull request", "Rain:", "pause"}},
}

// mixedOrganizationSelectionExamplePattern identifies a runnable example that
// combines an organization selector with an exact repository and path selector
// without freezing the example's owner or repository names.
var mixedOrganizationSelectionExamplePattern = regexp.MustCompile(`(?m)^\s*orgtop\s+--org\s+\S+\s+--repo\s+\S+\s+--path\s+\S+.*$`)

// rainWindowsSectionID marks the section that documents Rain's recency windows.
// The preset checks are scoped to it, because durations as ordinary as `6h` also
// occur in unrelated prose, and a whole-document search would pass whether or
// not the windows are documented at all.
const rainWindowsSectionID = "rain-windows"

// documentedRainWindows are the presets Rain offers, in the order `+` steps
// through them. Like documentedControls this repeats the shipped spelling
// rather than deriving it, because the context line is internal to internal/tui;
// documentation that stops naming a preset misdescribes the field an operator is
// looking at (FR-008, FR-012).
var documentedRainWindows = []string{"`15m`", "`30m`", "`60m`", "`6h`", "`24h`", "`7d`", "`available`"}

// documentedRainWindowClaims are the claims the section states in prose: which
// preset a session starts at, what `available` does and does not mean, and what
// the separate Interesting Now sample means. The bound and sample claims keep
// the documentation from promising complete history or an importance ranking
// for a bounded snapshot.
var documentedRainWindowClaims = []string{
	"defaults to `24h`",
	"newest 100",
	"not complete repository history",
	"last 15 minutes",
	"Scope-fair recent-event sample",
	"not an importance ranking",
	"independent of Rain's selected window",
}

// helpRainWindowClaims are the same honest bounds and Interesting Now meaning
// stated without README's markdown, so the binary's own help and the user
// document cannot drift apart:
// FR-012 promises the presets and the current-snapshot meaning of `available`
// in both surfaces, and a reader who never opens README still gets them. The
// starting preset is claimed as the phrase rather than as the bare `24h`, which
// the preset list already carries: help that named the presets but stopped
// saying which one a session opens at would otherwise pass.
var helpRainWindowClaims = []string{
	"starts at 24h",
	"newest 100",
	"not complete repository history",
	"last 15m",
	"Scope-fair recent-event sample",
	"not an importance ranking",
}

// enrichmentCacheSectionID marks the section that documents the local
// enrichment cache: where it lives, what it keeps, the bounds and cleanup that
// keep it from growing without limit, and the two controls that disable and
// remove it.
const enrichmentCacheSectionID = "enrichment-cache"

// githubRequestsSectionID marks the section that documents what one refresh
// spends at GitHub and what the user sees when a limit or a cache failure
// degrades it.
const githubRequestsSectionID = "github-requests"

// rainMembershipSectionID marks the section that documents Rain's column
// membership and its motion pause. Both are scoped to their own section,
// because words as ordinary as "pause" and "column" occur in unrelated prose.
const rainMembershipSectionID = "rain-membership"

// cacheLocationClaims are the fixed location facts the user document states,
// derived from the cache package rather than repeated, so a renamed database,
// lock, or directory fails here instead of sending a user to a path that no
// longer exists. The root is a placeholder: only the names beneath it are
// fixed, while the user cache directory itself is the platform's.
func cacheLocationClaims() []string {
	location := cache.LocationIn(filepath.FromSlash("/root"))
	return []string{
		filepath.Base(location.Directory()),
		filepath.Base(location.Database()),
		filepath.Base(location.Lock()),
	}
}

// documentedCacheClaims are the closed RG-005 facts a user needs before
// trusting, bounding, or removing the cache: what it does and does not keep,
// how long a record stays usable, the bounds cleanup converges toward, the
// deterministic eviction order, the two controls, and the honest degraded state
// a failed cache publishes instead of a wrong answer.
var documentedCacheClaims = []string{
	"user cache directory",
	"credential",
	"30 days",
	"10,000",
	"250,000",
	"128 mib",
	"least recently used",
	"bounded",
	"--no-cache",
	"--reset-cache",
	"disposable",
	"cache degraded",
}

// documentedRequestClaims are the API-cost and degraded-behavior facts FR-012
// requires: the per-refresh repository cost, the additional changed-file
// requests enrichment may spend, the hourly budget those are spent from, the
// badge a limit publishes with its instructed retry, and the unknown membership
// a limited or failed refresh leaves rather than guessing.
var documentedRequestClaims = []string{
	"5000",
	"one request per selected repository per refresh",
	"rate limited",
	"retry",
	"unknown",
	"never guessed",
}

// documentedRainMembershipClaims are FR-008's column and pause semantics: one
// event that belongs to several visible Scopes is drawn in each of their
// columns rather than assigned to one, and `p` freezes motion and ageing
// without pausing the refresh that keeps arriving behind it.
var documentedRainMembershipClaims = []string{
	"every matching scope column",
	"one normalized event",
	"does not stop polling",
	"freezes",
	"queued",
	"resume",
}

// streamColumnsSectionID marks the section that describes Stream's columns. The
// column checks are scoped to it, because names as ordinary as "age" and
// "repository" also occur in the usage prose, and a whole-document search for
// them would pass whether or not the columns are documented at all. The marker
// is a stable identifier rather than the heading's text, so the section can be
// renamed, promoted, or nested without changing what is searched.
const streamColumnsSectionID = "stream-columns"

// documentedStreamColumns are the columns Stream renders, in the order its
// heading row names them. Like documentedControls this repeats the shipped
// spelling rather than deriving it, because the heading row is internal to
// internal/tui; documentation that stops naming a column misdescribes the view
// an operator is looking at (FR-010, FR-011). Each is quoted as the README
// quotes it, so the check cannot be satisfied by the same word used as ordinary
// prose inside the section, such as the sentence explaining that times are ages.
var documentedStreamColumns = []string{"`age`", "`repository`", "`category`", "`actor · description`"}

// pathDiagnosticsSectionID marks the section that documents the diagnostics an
// invalid `--path` value produces. The offset checks are scoped to it, because a
// whole-document search for a quoted diagnostic would also be satisfied by an
// unrelated example elsewhere in the prose.
const pathDiagnosticsSectionID = "path-diagnostics"

// pathDiagnosticExamples are the `--path` values whose diagnostic the user
// document must quote. They are the RG-002 offset examples — empty input,
// leading slash, repeated slash, and trailing slash — in the qualified form,
// whose offset origin is otherwise unobservable, plus one bare value and one
// malformed qualified repository prefix, whose pattern is invalid too so the
// row evidences the precedence as well. Together they pin the origin the binary
// counts from: the component the diagnostic quotes, not the whole value.
var pathDiagnosticExamples = []string{
	"acme/api:",
	"acme/api:/src",
	"acme/api:src//api",
	"acme/api:src/",
	"/src",
	"acme/*:src//x",
}

// documentedOffsetOrigin are the claims the section states in prose, so the
// origin is readable without deriving it from the quoted examples. The third
// claim keeps the offset promise scoped: only a pattern diagnostic carries a
// byte offset, while a malformed qualified repository prefix carries none, so
// the prose cannot generalize past the messages the binary actually reports.
var documentedOffsetOrigin = []string{"zero-based", "counted from", "no byte offset"}

// sectionMarker is the comment that identifies a section by id.
func sectionMarker(id string) string {
	return "<!-- docs:" + id + " -->"
}

// documentSection returns the part of doc that belongs to the section marked
// with id: its heading and everything up to the next heading of the same or
// shallower depth. It reports whether the marked section exists, so a check
// scoped to a missing section fails rather than searching an empty window.
func documentSection(doc, id string) (string, bool) {
	marker := sectionMarker(id)
	start := strings.Index(doc, marker)
	if start < 0 {
		return "", false
	}

	lines := strings.Split(doc[start+len(marker):], "\n")
	depth := 0
	fenced := false
	var section []string
	for _, line := range lines {
		if isFence(line) {
			fenced = !fenced
		}
		level := 0
		if !fenced {
			level = headingDepth(line)
		}
		if depth == 0 {
			if level == 0 {
				continue
			}
			depth = level
			section = append(section, line)
			continue
		}
		if level > 0 && level <= depth {
			break
		}
		section = append(section, line)
	}
	if depth == 0 {
		return "", false
	}
	return strings.Join(section, "\n"), true
}

// isFence reports whether line opens or closes a fenced code block. A fence may
// be indented by up to three spaces, like a heading.
func isFence(line string) bool {
	trimmed := indentedContent(line)
	return strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")
}

// headingDepth returns the ATX heading depth of line, or 0 when it is not a
// heading. A line indented by four or more spaces is an indented code block
// rather than a heading, and a `#` inside a code block is not a heading at all;
// treating either as one would silently truncate the section window a check
// searches.
func headingDepth(line string) int {
	trimmed := indentedContent(line)
	depth := len(trimmed) - len(strings.TrimLeft(trimmed, "#"))
	if depth == 0 || depth > 6 || !strings.HasPrefix(trimmed[depth:], " ") {
		return 0
	}
	return depth
}

// indentedContent returns line without its leading indentation, or the empty
// string when the indentation is four or more spaces and the line is therefore
// code rather than markup.
func indentedContent(line string) string {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) >= 4 {
		return ""
	}
	return trimmed
}

// readDocumentationSet reads the documents the checks resolve over.
func readDocumentationSet(t *testing.T) documentSet {
	t.Helper()

	docs := make(documentSet, len(documentPaths))
	for _, path := range documentPaths {
		docs[path] = readFile(t, filepath.Join(repoRoot, path))
	}
	return docs
}

// activeSpecVersion returns the spec version the repository is building against.
func activeSpecVersion(t *testing.T) string {
	t.Helper()

	match := activeSpecVersionPattern.FindStringSubmatch(readFile(t, stateFile))
	if match == nil {
		t.Fatalf("%s declares no active_spec_version", stateFile)
	}
	return match[1]
}

// deferredClaims returns the capabilities version does not ship. An unlisted
// version fails loudly: a new active spec has to be reviewed against the deny
// list rather than inheriting the previous release's silently.
func deferredClaims(t *testing.T, version string) []string {
	t.Helper()

	claims, ok := deferredClaimsBySpec[version]
	if !ok {
		t.Fatalf("no deferred-capability list is declared for the active spec %s", version)
	}
	return claims
}

// documentedInvocation returns the usage the binary itself declares.
func documentedInvocation(t *testing.T) string {
	t.Helper()

	var usage strings.Builder
	if _, err := cli.ParseArgs(releaseBinary, nil, &usage); err == nil {
		t.Fatal("parsing an empty argument list must be rejected")
	}
	return usage.String()
}

// invocationProblems reports the invocation lines the binary declares that the
// user document does not show. Deriving them from the parser rather than
// repeating the string means a renamed or reshaped flag fails here instead of
// misleading a first-time user.
func invocationProblems(readme, usage string) []string {
	var problems []string
	for _, line := range strings.Split(usage, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "Usage:") {
			continue
		}
		if !strings.Contains(readme, strings.TrimPrefix(line, "Usage: ")) {
			problems = append(problems, "the invocation "+line+" is not documented")
		}
	}
	if !strings.Contains(readme, "--repo acme/backend --repo acme/frontend") {
		problems = append(problems, "the repeated --repo form that selects several repositories is not shown")
	}
	return problems
}

// credentialContractProblems guards FR-011 and A-004: the credential precedence
// is stated in the order the resolver applies it, and the gh fallback a user has
// to set up is named.
func credentialContractProblems(readme string) []string {
	return orderedClaimProblems(readme, []string{"GH_TOKEN", "GITHUB_TOKEN", "gh auth token", "gh auth login"},
		func(step string) string { return step + " is not documented" },
		func(step string) string { return step + " is documented before the step that precedes it" },
	)
}

// orderedClaimProblems reports the claims that doc does not state, and those it
// states out of the given order. Each claim is matched at or after the end of
// the previous claim's match, so the check asserts the sequence of the claims
// themselves rather than where each claim's text first happens to appear:
// prose that names a claim ahead of the ordered list it belongs to neither
// fails a document that is in order nor excuses one that is not. A claim that
// is present but never after its predecessor is out of order, not missing, so
// the two failures stay distinguishable in the diagnostic.
func orderedClaimProblems(doc string, claims []string, missing, outOfOrder func(claim string) string) []string {
	var problems []string
	cursor := 0
	for _, claim := range claims {
		offset := strings.Index(doc[cursor:], claim)
		switch {
		case offset >= 0:
			cursor += offset + len(claim)
		case strings.Contains(doc, claim):
			problems = append(problems, outOfOrder(claim))
		default:
			problems = append(problems, missing(claim))
		}
	}
	return problems
}

// pollingAndControlProblems guards the polling semantics that explain why data
// is not live and the controls the shell implements.
func pollingAndControlProblems(readme string) []string {
	var problems []string
	for _, required := range []string{"POLLING", "not live"} {
		if !strings.Contains(readme, required) {
			problems = append(problems, required+" is not documented")
		}
	}
	for _, control := range documentedControls {
		if !strings.Contains(readme, control) {
			problems = append(problems, "the "+control+" control is not documented")
		}
	}
	return problems
}

// viewSelectionProblems guards the v0.2.0 primary-view inventory and rejects the
// pre-release README's claim that the product has only two views.
func viewSelectionProblems(readme string) []string {
	section, ok := documentSection(readme, viewSelectionSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(viewSelectionSectionID) + " section introducing the primary views"}
	}

	lowered := strings.ToLower(section)
	var problems []string
	for _, claim := range []string{"three primary views", "overview", "stream", "local event detail", "rain", "interesting now"} {
		if !strings.Contains(lowered, claim) {
			problems = append(problems, "the view inventory does not state "+claim)
		}
	}
	for _, stale := range []string{"two views", "organization-wide repository selection"} {
		if strings.Contains(strings.ToLower(readme), stale) {
			problems = append(problems, "the README still contains the obsolete claim "+stale)
		}
	}
	return problems
}

// overviewCountsProblems guards the revised event/evidence labels and the
// retained-snapshot bounds that make Overview's numbers honest observations.
func overviewCountsProblems(readme string) []string {
	section, ok := documentSection(readme, overviewCountsSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(overviewCountsSectionID) + " section explaining Overview counts"}
	}

	lowered := strings.ToLower(section)
	var problems []string
	for _, claim := range []string{
		"pr event",
		"current pr evidence",
		"retained snapshot",
		"newest 100",
		"newest 500",
		"no activity in retained snapshot",
		"no confirmed activity · u unknown",
		"complete history",
		"distinct, open, or waiting",
	} {
		if !strings.Contains(lowered, claim) {
			problems = append(problems, "the Overview counts section does not state "+claim)
		}
	}
	return problems
}

// organizationSelectionProblems guards the closed RG-010 user contract without
// coupling the test to the README's heading names or paragraph layout.
func organizationSelectionProblems(readme string) []string {
	section, ok := documentSection(readme, organizationSelectionSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(organizationSelectionSectionID) + " section documenting organization selection"}
	}

	lowered := strings.ToLower(section)
	var problems []string
	for _, claim := range []string{
		"--org",
		"--repo 'organization/*'",
		"--include-archived",
		"--include-forks",
		"mixed",
		fmt.Sprintf("%d distinct repositories", domain.MaxSelectedRepositories),
		fmt.Sprintf("%d total scopes", domain.MaxScopes),
		"deterministic",
		"truncat",
		"omitt",
		"more may remain",
		"whole organization",
	} {
		if !strings.Contains(lowered, strings.ToLower(claim)) {
			problems = append(problems, "the organization selection section does not state "+claim)
		}
	}
	if !mixedOrganizationSelectionExamplePattern.MatchString(section) {
		problems = append(problems, "the organization selection section does not include a mixed --org/--repo/--path example")
	}
	return problems
}

// streamDetailControlProblems guards the T-108/T-111 interaction contract:
// focus is visible, Enter opens local detail, and Escape returns to the same
// focused event and viewport. It also guards the keys v0.3.0 FR-009 adds, each in
// its own row of the controls table.
func streamDetailControlProblems(readme string) []string {
	section, ok := documentSection(readme, streamControlsSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(streamControlsSectionID) + " section documenting Stream controls"}
	}

	lowered := strings.ToLower(section)
	var problems []string
	for _, claim := range []string{
		"visible focus",
		"focus marker",
		"enter detail",
		"esc back",
		"event detail",
		"returns to that event and its viewport",
	} {
		if !strings.Contains(lowered, claim) {
			problems = append(problems, "the Stream controls section does not state "+claim)
		}
	}
	for _, control := range documentedInvestigationControls {
		problems = append(problems, orderedClaimProblems(controlRow(section, control.key), control.claims,
			func(claim string) string { return "the " + control.key + " control does not state " + claim },
			func(claim string) string { return "the " + control.key + " control states " + claim + " out of order" },
		)...)
	}
	return problems
}

// controlRow returns the row of the controls table that documents key, or the
// empty string when there is none.
func controlRow(section, key string) string {
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "| "+key+" |") {
			return line
		}
	}
	return ""
}

// contributorClaimProblems guards the contributor-facing claims. They are
// satisfied by any document in the set, so the local gate command can live in
// CONTRIBUTING.md with the rest of the contributor material.
func contributorClaimProblems(docs documentSet) []string {
	var problems []string
	for _, required := range []string{"task check"} {
		found := false
		for _, doc := range docs {
			if strings.Contains(doc, required) {
				found = true
				break
			}
		}
		if !found {
			problems = append(problems, required+" is documented in no document of the set")
		}
	}
	return problems
}

// deferredClaimProblems reports the deferred capabilities a document promises.
// Claims match on word boundaries, so ordinary prose about a "constraint" or
// "research" does not fail the gate for a capability it does not mention.
func deferredClaimProblems(doc string, claims []string) []string {
	var problems []string
	for _, claim := range claims {
		if regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(claim) + `\b`).MatchString(doc) {
			problems = append(problems, "the deferred capability "+claim+" is claimed")
		}
	}
	return problems
}

// staleClaimProblems keeps the documentation from describing an implemented
// milestone as unbuilt.
func staleClaimProblems(doc string) []string {
	var problems []string
	lowered := strings.ToLower(doc)
	for _, stale := range []string{"not implemented yet", "design document"} {
		if strings.Contains(lowered, stale) {
			problems = append(problems, "it still says "+stale)
		}
	}
	return problems
}

// versionAndHelpFlagProblems guards FR-011 for the two flags a bug reporter is
// asked to run first: both spellings of each are named, or a downloaded binary
// cannot be identified from its documentation.
func versionAndHelpFlagProblems(readme string) []string {
	var problems []string
	for _, flag := range []string{"--version", "-v", "--help", "-h"} {
		if !strings.Contains(readme, "`"+flag+"`") {
			problems = append(problems, "the "+flag+" flag is not documented")
		}
	}
	return problems
}

// streamColumnProblems guards FR-011 for the surface T-020 through T-023
// changed: Stream's columns are named in their own section, times are described
// as ages at the last successful refresh rather than clock times, and the two
// affordances that explain an incomplete row or list — the coverage disclosure
// and the shortening mark — are documented.
func streamColumnProblems(readme string) []string {
	lowered := strings.ToLower(readme)
	section, ok := documentSection(lowered, streamColumnsSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(streamColumnsSectionID) + " section describing the Stream columns"}
	}

	var problems []string
	for _, column := range documentedStreamColumns {
		if !strings.Contains(section, column) {
			problems = append(problems, "the Stream "+column+" column is not described")
		}
	}
	for _, required := range []string{"age at the last successful refresh", "shortened", "showing"} {
		if !strings.Contains(lowered, required) {
			problems = append(problems, required+" is not documented")
		}
	}
	return problems
}

// documentedPathDiagnostics returns the diagnostic each example value produces,
// derived from the parser rather than repeated, so documentation that quotes a
// stale offset, cause, or quoted component fails here instead of misleading the
// user who is reading it to fix an invocation.
func documentedPathDiagnostics(t *testing.T) []string {
	t.Helper()

	diagnostics := make([]string, 0, len(pathDiagnosticExamples))
	for _, value := range pathDiagnosticExamples {
		_, err := cli.ParseArgs(releaseBinary, []string{"--path", value}, io.Discard)
		if err == nil {
			t.Fatalf("--path %q must be rejected", value)
		}
		diagnostics = append(diagnostics, err.Error())
	}
	return diagnostics
}

// pathDiagnosticProblems guards FR-011 for the RG-002 offset origin: the user
// document states it and quotes the diagnostics the binary actually reports for
// a qualified value, whose pattern offsets are counted from the pattern alone.
func pathDiagnosticProblems(readme string, diagnostics []string) []string {
	section, ok := documentSection(readme, pathDiagnosticsSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(pathDiagnosticsSectionID) + " section documenting the path diagnostics"}
	}

	lowered := strings.ToLower(section)
	var problems []string
	for _, claim := range documentedOffsetOrigin {
		if !strings.Contains(lowered, claim) {
			problems = append(problems, "the offset origin does not state "+claim)
		}
	}
	for _, diagnostic := range diagnostics {
		if !strings.Contains(section, diagnostic) {
			problems = append(problems, "the diagnostic "+diagnostic+" is not documented")
		}
	}
	return problems
}

// enrichmentCacheProblems guards FR-005 and FR-012 for the cache a user can
// find, bound, disable, and delete. The location facts are derived; the policy
// facts are stated, so documentation that keeps the flags but drops the bounds
// or the eviction order fails rather than leaving the cache's growth unexplained.
func enrichmentCacheProblems(readme string) []string {
	section, ok := documentSection(readme, enrichmentCacheSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(enrichmentCacheSectionID) + " section documenting the enrichment cache"}
	}

	lowered := strings.ToLower(section)
	var problems []string
	for _, claim := range cacheLocationClaims() {
		if !strings.Contains(lowered, strings.ToLower(claim)) {
			problems = append(problems, "the enrichment cache section does not name "+claim)
		}
	}
	for _, claim := range documentedCacheClaims {
		if !strings.Contains(lowered, claim) {
			problems = append(problems, "the enrichment cache section does not state "+claim)
		}
	}
	return problems
}

// githubRequestProblems guards FR-012's API-cost half: enrichment can spend
// requests beyond the one per repository a refresh already costs, and the
// rate-limited and degraded states that follow are named as the operator sees
// them. The enrichment budget is derived from the shipped bounds, so raising or
// lowering it fails here instead of understating what a refresh may spend.
func githubRequestProblems(readme string) []string {
	section, ok := documentSection(readme, githubRequestsSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(githubRequestsSectionID) + " section documenting GitHub request cost"}
	}

	lowered := strings.ToLower(section)
	var problems []string
	budget := fmt.Sprintf("%d changed-file requests", enrichment.DefaultBounds().Requests)
	if !strings.Contains(lowered, budget) {
		problems = append(problems, "the GitHub requests section does not state the enrichment budget of "+budget)
	}
	for _, claim := range documentedRequestClaims {
		if !strings.Contains(lowered, claim) {
			problems = append(problems, "the GitHub requests section does not state "+claim)
		}
	}
	return problems
}

// rainMembershipProblems guards FR-008's overlap and pause semantics, which the
// windows section deliberately does not carry: a window says how long an event
// is kept, while these say where it is drawn and what freezes when motion stops.
func rainMembershipProblems(readme string) []string {
	section, ok := documentSection(readme, rainMembershipSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(rainMembershipSectionID) + " section documenting Rain membership and pause"}
	}

	lowered := strings.ToLower(section)
	var problems []string
	for _, claim := range documentedRainMembershipClaims {
		if !strings.Contains(lowered, claim) {
			problems = append(problems, "the Rain membership section does not state "+claim)
		}
	}
	return problems
}

// helpCacheProblems guards FR-012's help-text half for the cache and its API
// cost: a reader who never opens README still learns where the cache lives, how
// it is bounded, how to disable or remove it, and that enrichment spends
// additional requests whose limit is visible. The names and the budget are
// derived from the same packages the README checks read, so the two surfaces
// cannot drift apart.
func helpCacheProblems(usage string) []string {
	var problems []string
	claims := append(cacheLocationClaims(),
		"30 days", "10,000", "250,000", "128 MiB",
		"least recently used", "--no-cache", "--reset-cache",
		fmt.Sprintf("%d changed-file requests", enrichment.DefaultBounds().Requests),
		"RATE LIMITED",
	)
	for _, claim := range claims {
		if !strings.Contains(usage, claim) {
			problems = append(problems, "the help text does not state "+claim)
		}
	}
	return problems
}

// rainWindowProblems guards FR-008 and FR-012 for the surface T-103 changed:
// the Rain windows are named in their own section with the preset the session
// starts at, and `available` is described as the bounded current snapshot
// rather than as complete history.
func rainWindowProblems(readme string) []string {
	section, ok := documentSection(readme, rainWindowsSectionID)
	if !ok {
		return []string{"there is no " + sectionMarker(rainWindowsSectionID) + " section documenting the Rain windows"}
	}

	problems := orderedClaimProblems(section, documentedRainWindows,
		func(window string) string { return "the Rain " + window + " window is not documented" },
		func(window string) string { return "the Rain " + window + " window is documented out of preset order" },
	)
	for _, claim := range documentedRainWindowClaims {
		if !strings.Contains(section, claim) {
			problems = append(problems, "the Rain windows section does not state "+claim)
		}
	}
	return problems
}

// helpRainWindowProblems guards FR-012's help-text half: the binary's usage
// names every Rain preset, in the order `+` steps through them, and states what
// `available` does and does not cover. It reads the same preset list the README
// check does, so documenting a preset in one surface alone fails here.
func helpRainWindowProblems(usage string) []string {
	presets := make([]string, 0, len(documentedRainWindows))
	for _, quoted := range documentedRainWindows {
		presets = append(presets, strings.Trim(quoted, "`"))
	}
	problems := orderedClaimProblems(usage, presets,
		func(window string) string { return "the help text does not name the Rain " + window + " window" },
		func(window string) string {
			return "the help text names the Rain " + window + " window out of preset order"
		},
	)
	for _, claim := range helpRainWindowClaims {
		if !strings.Contains(usage, claim) {
			problems = append(problems, "the help text does not state "+claim)
		}
	}
	return problems
}

// TestInterestingNowSpecUsesTheDisclosedCollapseForms keeps the normative
// RG-007 section in step with the shipped renderer. It reads v0.2.0 whichever
// spec is active, because v0.3.0 FR-001 keeps that contract in force without
// restating it. The section is bounded by its stable heading anchors so older
// references remain valid while its exact presentation contract can evolve
// without leaving contradictory forms behind.
func TestInterestingNowSpecUsesTheDisclosedCollapseForms(t *testing.T) {
	spec := readFile(t, filepath.Join(repoRoot, "specs", "v0.2.0.md"))
	start := strings.Index(spec, "### RG-007 Interesting Now Selection Contract")
	if start < 0 {
		t.Fatal("specs/v0.2.0.md does not contain the RG-007 boundary")
	}
	end := strings.Index(spec[start:], "### RG-008 Shared Visual Semantics Contract")
	if end < 0 {
		t.Fatal("specs/v0.2.0.md does not contain the RG-007 and RG-008 boundaries")
	}
	section := spec[start : start+end]

	for _, form := range []string{
		"Interesting Now (last 15m): D shown · H hidden · O omitted",
		"I15m: D shown H hidden O omitted",
		"I15m:D/H/O",
		"q I15+",
		"widths 20 and above fit worst-case compact accounting",
	} {
		if !strings.Contains(section, form) {
			t.Errorf("RG-007 does not state the amended form %q", form)
		}
	}
	for _, stale := range []string{
		"Interesting Now: D shown · H hidden · O omitted",
		"I: D shown H hidden O omitted",
		"I:D/H/O",
		"I:0/20/480",
		"q I+",
		"6-16-cell case uses `I+`",
	} {
		if strings.Contains(section, stale) {
			t.Errorf("RG-007 still contains the superseded form %q", stale)
		}
	}
}

// TestDocumentationDescribesTheShippedSurface runs every check over the
// repository's own documentation set. It is the gate FR-011 and FR-012 rest on:
// documentation that stops describing the shipped surface, or starts promising
// an unshipped one, fails the build.
func TestDocumentationDescribesTheShippedSurface(t *testing.T) {
	t.Parallel()

	docs := readDocumentationSet(t)
	readme := docs[userDocument]
	checks := map[string][]string{
		"invocation":             invocationProblems(readme, documentedInvocation(t)),
		"credential contract":    credentialContractProblems(readme),
		"polling and controls":   pollingAndControlProblems(readme),
		"view selection":         viewSelectionProblems(readme),
		"Overview counts":        overviewCountsProblems(readme),
		"organization selection": organizationSelectionProblems(readme),
		"Stream detail controls": streamDetailControlProblems(readme),
		"contributor claims":     contributorClaimProblems(docs),
		"version and help":       versionAndHelpFlagProblems(readme),
		"Stream columns":         streamColumnProblems(readme),
		"Rain windows":           rainWindowProblems(readme),
		"Rain membership":        rainMembershipProblems(readme),
		"enrichment cache":       enrichmentCacheProblems(readme),
		"GitHub requests":        githubRequestProblems(readme),
		"cache help":             helpCacheProblems(documentedInvocation(t)),
		"Rain window help":       helpRainWindowProblems(documentedInvocation(t)),
		"path diagnostics":       pathDiagnosticProblems(readme, documentedPathDiagnostics(t)),
		"deferred capabilities":  deferredClaimProblems(readme, deferredClaims(t, activeSpecVersion(t))),
		"stale claims":           staleClaimProblems(readme),
	}
	for name, problems := range checks {
		for _, problem := range problems {
			t.Errorf("%s: %s check failed: %s", userDocument, name, problem)
		}
	}
}
