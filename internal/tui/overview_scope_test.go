package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/fmueller/orgtop/internal/domain"
)

// pathScope builds the path Scope of the repository from one leading literal
// segment followed by `/**`.
func pathScope(t *testing.T, repository, segment string) domain.Scope {
	t.Helper()
	matcher, err := domain.NewPathMatcher([]domain.MatcherToken{
		domain.LiteralToken(segment), domain.SeparatorToken(), domain.RecursiveToken(),
	})
	if err != nil {
		t.Fatalf("NewPathMatcher(%q) returned error: %v", segment, err)
	}
	scope, err := domain.NewPathScope(testRepository(t, repository), matcher)
	if err != nil {
		t.Fatalf("NewPathScope(%q, %q) returned error: %v", repository, segment, err)
	}
	return scope
}

// scopeSet builds the validated selection of the Scopes.
func scopeSet(t *testing.T, scopes ...domain.Scope) domain.ScopeSet {
	t.Helper()
	set, err := domain.NewScopeSet(scopes)
	if err != nil {
		t.Fatalf("NewScopeSet returned error: %v", err)
	}
	return set
}

// scopedModel returns a current model publishing the retained evidence against
// the selection, exactly as a successful refresh does.
func scopedModel(t *testing.T, scopes domain.ScopeSet, retained []domain.EventEvidence) Model {
	t.Helper()
	model, err := New(context.Background(), scopes, &fakeSource{})
	if err != nil {
		t.Fatalf("building the scoped test model failed: %v", err)
	}
	model.state.Scopes = scopes
	model.state.Scoped = domain.NewRetainedSnapshot(scopes, retained, false)
	model.state.Freshness = FreshnessCurrent
	return model
}

// evidenceFor builds count retained pushes of the repository, each settled at
// the outcome, with identifiers unique across the whole fixture.
func evidenceFor(t *testing.T, prefix, repository string, count int, outcome domain.EvidenceOutcome) []domain.EventEvidence {
	t.Helper()
	retained := make([]domain.EventEvidence, 0, count)
	for index := range count {
		event := testEvent(t, prefix+strconv.Itoa(index), repository, domain.CategoryPush, domain.EntityCommit)
		retained = append(retained, domain.EventEvidence{Event: event, Outcome: outcome})
	}
	return retained
}

// withoutFocusPrefix returns the row behind Overview's focus prefix.
func withoutFocusPrefix(row string) string {
	return strings.TrimLeft(row, "▸> ")
}

// rowFor returns the rendered body row carrying the Scope token.
func rowFor(t *testing.T, rows []string, token string) string {
	t.Helper()
	for _, row := range rows {
		if strings.HasPrefix(withoutFocusPrefix(row), token+" ") {
			return row
		}
	}
	t.Fatalf("no rendered row carries the Scope token %q:\n%v", token, rows)
	return ""
}

// TestOverviewRendersMixedScopesInPreparedOrder guards RG-012/A-075: Overview
// renders one row per selected Scope, labels it with the globally ordinal
// presentation token, and follows the prepared confirmed-activity order.
func TestOverviewRendersMixedScopesInPreparedOrder(t *testing.T) {
	api, web := "acme/api", "acme/web"
	scopes := scopeSet(t,
		domain.NewRepositoryScope(testRepository(t, web)),
		pathScope(t, api, "src"),
		domain.NewRepositoryScope(testRepository(t, api)),
		pathScope(t, api, "docs"),
	)
	retained := append(
		evidenceFor(t, "src", api, 3, completeEvidence(t, "src/main.go")),
		evidenceFor(t, "docs", api, 1, completeEvidence(t, "docs/readme.md"))...,
	)

	rows := bodyLines(t, renderAt(t, scopedModel(t, scopes, retained), 120, wideHeight))

	wantLabels := []string{
		"R1 acme/api",
		"P3 acme/api:src/**",
		"P2 acme/api:docs/**",
		"R4 acme/web",
	}
	if len(rows) != len(wantLabels) {
		t.Fatalf("overview rendered %d rows, want one per Scope:\n%v", len(rows), rows)
	}
	for index, want := range wantLabels {
		if !strings.HasPrefix(withoutFocusPrefix(rows[index]), want) {
			t.Errorf("row %d is %q, want it to start with the Scope label %q", index, rows[index], want)
		}
	}
}

// TestOverviewNeverPresentsAPathScopeAsARepository guards FR-007: a path Scope
// stays distinguishable and is never spelled as a synthetic repository.
func TestOverviewNeverPresentsAPathScopeAsARepository(t *testing.T) {
	api := "acme/api"
	scopes := scopeSet(t, domain.NewRepositoryScope(testRepository(t, api)), pathScope(t, api, "src"))

	rows := bodyLines(t, renderAt(t, scopedModel(t, scopes,
		evidenceFor(t, "src", api, 2, completeEvidence(t, "src/main.go"))), 120, wideHeight))

	path := rowFor(t, rows, "P2")
	if !strings.Contains(path, "acme/api:src/**") {
		t.Errorf("the path Scope row %q does not carry its repository and pattern", path)
	}
	repository := rowFor(t, rows, "R1")
	if strings.Contains(repository, ":") {
		t.Errorf("the repository Scope row %q carries a path pattern", repository)
	}
}

// TestOverviewReportsLowerBoundActivityWithUnknownCoverage guards A-037: the
// activity count includes only confirmed members, the unknown total stays
// visible beside it, and neither empty state is spelled as the other.
func TestOverviewReportsLowerBoundActivityWithUnknownCoverage(t *testing.T) {
	api := "acme/api"
	scopes := scopeSet(t, domain.NewRepositoryScope(testRepository(t, api)), pathScope(t, api, "src"))
	retained := append(append(
		evidenceFor(t, "member", api, 12, completeEvidence(t, "src/main.go")),
		evidenceFor(t, "other", api, 5, completeEvidence(t, "docs/readme.md"))...),
		evidenceFor(t, "unknown", api, 3, domain.FailedOutcome("upstream failed"))...,
	)

	rows := bodyLines(t, renderAt(t, scopedModel(t, scopes, retained), 120, wideHeight))

	if path := rowFor(t, rows, "P2"); !strings.Contains(path, "12 activity"+separator+"3 unknown") {
		t.Errorf("the path Scope row %q does not report 12 activity · 3 unknown", path)
	}
}

func TestOverviewDistinguishesAllUnknownCoverageFromNoActivity(t *testing.T) {
	api := "acme/api"
	scopes := scopeSet(t, domain.NewRepositoryScope(testRepository(t, api)), pathScope(t, api, "src"))

	cases := []struct {
		name     string
		retained []domain.EventEvidence
		want     string
		unwanted string
	}{
		{
			name:     "all unknown",
			retained: evidenceFor(t, "unknown", api, 3, domain.FailedOutcome("upstream failed")),
			want:     "No confirmed activity" + separator + "3 unknown",
		},
		{
			name:     "complete evidence without a match",
			retained: evidenceFor(t, "other", api, 2, completeEvidence(t, "docs/readme.md")),
			want:     "No activity",
			unwanted: "unknown",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			rows := bodyLines(t, renderAt(t, scopedModel(t, scopes, testCase.retained), 120, wideHeight))
			path := rowFor(t, rows, "P2")
			if !strings.Contains(path, testCase.want) {
				t.Errorf("the path Scope row %q does not report %q", path, testCase.want)
			}
			if testCase.unwanted != "" && strings.Contains(path, testCase.unwanted) {
				t.Errorf("the path Scope row %q reports %q without any unknown evidence", path, testCase.unwanted)
			}
		})
	}
}

// TestOverviewQualifiesCurrentPRMembership guards A-039: qualified members are
// counted inside the activity total and disclosed separately.
func TestOverviewQualifiesCurrentPRMembership(t *testing.T) {
	api := "acme/api"
	scopes := scopeSet(t, domain.NewRepositoryScope(testRepository(t, api)), pathScope(t, api, "src"))
	current := domain.CompleteOutcome(domain.ProvenanceCurrentPR, mustChangedPaths(t, "src/main.go"))
	retained := append(
		evidenceFor(t, "member", api, 10, completeEvidence(t, "src/main.go")),
		evidenceFor(t, "current", api, 2, current)...,
	)

	rows := bodyLines(t, renderAt(t, scopedModel(t, scopes, retained), 120, wideHeight))

	if path := rowFor(t, rows, "P2"); !strings.Contains(path, "12 activity"+separator+"2 current PR evidence") {
		t.Errorf("the path Scope row %q does not report 12 activity · 2 current PR evidence", path)
	}
}

// TestOverviewComposesActivityCurrentPRAndUnknown guards RG-004's own worked
// example: the three clauses appear together, in the contract's order, with the
// qualified current-PR members counted inside the activity total rather than
// beside it.
func TestOverviewComposesActivityCurrentPRAndUnknown(t *testing.T) {
	api := "acme/api"
	scopes := scopeSet(t, domain.NewRepositoryScope(testRepository(t, api)), pathScope(t, api, "src"))
	current := domain.CompleteOutcome(domain.ProvenanceCurrentPR, mustChangedPaths(t, "src/main.go"))
	retained := append(append(
		evidenceFor(t, "member", api, 10, completeEvidence(t, "src/main.go")),
		evidenceFor(t, "current", api, 2, current)...),
		evidenceFor(t, "unknown", api, 3, domain.FailedOutcome("upstream failed"))...,
	)

	rows := bodyLines(t, renderAt(t, scopedModel(t, scopes, retained), 140, wideHeight))

	want := "12 activity" + separator + "2 current PR evidence" + separator + "3 unknown"
	if path := rowFor(t, rows, "P2"); !strings.Contains(path, want) {
		t.Errorf("the path Scope row %q does not report %q", path, want)
	}
}

// TestOverviewUsesExplicitPREventAndEvidenceLabels guards T-109: the rich and
// compact row registers name the pull-request count as distinct source events
// and name current-PR membership as evidence, not as an open-PR backlog.
func TestOverviewUsesExplicitPREventAndEvidenceLabels(t *testing.T) {
	api := "acme/api"
	scopes := scopeSet(t, domain.NewRepositoryScope(testRepository(t, api)), pathScope(t, api, "src"))
	retained := []domain.EventEvidence{
		{
			Event:   testEvent(t, "pr", api, domain.CategoryPullRequest, domain.EntityPullRequest),
			Outcome: completeEvidence(t, "src/main.go"),
		},
		{
			Event:   testEvent(t, "review", api, domain.CategoryReview, domain.EntityPullRequest),
			Outcome: completeEvidence(t, "src/review.go"),
		},
		{
			Event:   testEvent(t, "comment", api, domain.CategoryComment, domain.EntityPullRequest),
			Outcome: domain.CompleteOutcome(domain.ProvenanceCurrentPR, mustChangedPaths(t, "src/comment.go")),
		},
	}
	model := scopedModel(t, scopes, retained)

	wide := rowFor(t, bodyLines(t, renderAt(t, model, 140, wideHeight)), "P2")
	for _, want := range []string{"3 activity", "1 current PR evidence", "3 PR events"} {
		if !strings.Contains(wide, want) {
			t.Errorf("wide Overview row %q omits %q", wide, want)
		}
	}
	if strings.Contains(wide, "pull request") {
		t.Errorf("wide Overview row %q still presents a pull-request identity label", wide)
	}

	narrow := rowFor(t, bodyLines(t, renderAt(t, model, narrowWidth, narrowHeight)), "P2")
	for _, want := range []string{"3 act", "1 PR~", "3 PR evts"} {
		if !strings.Contains(narrow, want) {
			t.Errorf("compact Overview row %q omits %q", narrow, want)
		}
	}
	if strings.Contains(strings.ToLower(narrow), "pull request") {
		t.Errorf("compact Overview row %q still presents a pull-request identity label", narrow)
	}

	compact := rowFor(t, bodyLines(t, renderAt(t, model, 60, narrowHeight)), "P2")
	for _, want := range []string{"1 cur PR~", "3 PR evts"} {
		if !strings.Contains(compact, want) {
			t.Errorf("compact Overview row %q omits %q", compact, want)
		}
	}

	noColor := model
	noColor.charset, noColor.capability = charsetASCII, capabilityNoColor
	noColorContent := ansi.Strip(renderAt(t, noColor, narrowWidth, narrowHeight))
	noColorRow := rowFor(t, bodyLines(t, noColorContent), "P2")
	if !strings.Contains(noColorRow, "PR evts") {
		t.Errorf("no-color ASCII Overview row omits the compact PR-event label:\n%s", noColorRow)
	}
}

// TestOverviewKeepsMixedScopesReadableAtTheMinimumTerminal guards A-081: at
// 40x10 every Scope keeps its token, one primary row survives, and no line
// exceeds the width.
func TestOverviewKeepsMixedScopesReadableAtTheMinimumTerminal(t *testing.T) {
	api := "acme/platform-integration-services"
	scopes := scopeSet(t,
		domain.NewRepositoryScope(testRepository(t, api)),
		pathScope(t, api, "services-and-adapters"),
	)
	content := renderAt(t, scopedModel(t, scopes,
		evidenceFor(t, "member", api, 2, completeEvidence(t, "services-and-adapters/main.go"))),
		narrowWidth, narrowHeight)

	assertFits(t, content, narrowWidth, narrowHeight)
	rows := bodyLines(t, content)
	if len(rows) == 0 {
		t.Fatalf("the 40x10 overview rendered no Scope row:\n%s", content)
	}
	if !strings.HasPrefix(withoutFocusPrefix(rows[0]), "R1 ") {
		t.Errorf("the 40x10 primary row %q loses its Scope token", rows[0])
	}
	for index, row := range rows {
		if rendered := lipgloss.Width(row); rendered > narrowWidth {
			t.Errorf("row %d is %d cells wide, want at most %d: %q", index, rendered, narrowWidth, row)
		}
	}
}

// TestOverviewShortensLongLabelsIntoTheRowBudget guards A-081/RG-012: the label
// budget is what the selected layout's counts leave of the view, so a Scope
// whose label would fill the width is shortened by RG-012's rule and its counts
// still render, rather than the label pushing the counts past the body cut.
func TestOverviewShortensLongLabelsIntoTheRowBudget(t *testing.T) {
	api := "acme/platform-integration-services-and-adapters-extended"
	scopes := scopeSet(t, domain.NewRepositoryScope(testRepository(t, api)))

	for _, width := range []int{narrowWidth, 80} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			content := renderAt(t, scopedModel(t, scopes,
				evidenceFor(t, "member", api, 2, completeEvidence(t, "src/main.go"))),
				width, wideHeight)

			rows := bodyLines(t, content)
			row := rowFor(t, rows, "R1")
			if rendered := lipgloss.Width(row); rendered > width {
				t.Errorf("row %q is %d cells wide, want at most %d", row, rendered, width)
			}
			if counts := countsOf(row); len(counts) != 3 {
				t.Errorf("row %q reports %v, want the three counts of a layout", row, counts)
			}
			counted := strings.TrimRight(row, " ")
			if !strings.HasSuffix(counted, "push") && !strings.HasSuffix(counted, "pushes") {
				t.Errorf("row %q does not end in the complete push count of its layout", row)
			}
			label, _, _ := strings.Cut(row, rowGap)
			if !strings.Contains(label, shortenedMark) {
				t.Errorf("label %q is not shortened into the budget the counts leave", label)
			}
		})
	}
}

// TestOverviewKeepsTokensAndCountsBesideTheFocusPrefix guards A-081: when the
// prefix leaves too few cells, the end of the counts is cut. A cut `P10` would
// name the Scope of `P1`, and a whole label would hide the counts.
func TestOverviewKeepsTokensAndCountsBesideTheFocusPrefix(t *testing.T) {
	api := "acme/platform-services"
	scopes := make([]domain.Scope, 0, 12)
	for index := range cap(scopes) {
		scopes = append(scopes, pathScope(t, api, fmt.Sprintf("s%02d", index)))
	}

	for _, testCase := range []struct {
		width  int
		events int
		want   string
	}{
		{width: narrowWidth - 1, events: 4, want: "4 act · 4 PR~ · 4 PR evts"},
		{width: narrowWidth, events: 4, want: "4 act · 4 PR~ · 4 PR evts"},
		{width: narrowWidth, events: 10, want: "10 act · 10 PR~ · 10 PR evts"},
	} {
		t.Run(fmt.Sprintf("%d events at %d", testCase.events, testCase.width), func(t *testing.T) {
			retained := make([]domain.EventEvidence, 0, testCase.events)
			for index := range testCase.events {
				retained = append(retained, domain.EventEvidence{
					Event:   testEvent(t, strconv.Itoa(index), api, domain.CategoryPullRequest, domain.EntityPullRequest),
					Outcome: domain.CompleteOutcome(domain.ProvenanceCurrentPR, mustChangedPaths(t, "s00/main.go")),
				})
			}
			content := renderAt(t, scopedModel(t, scopeSet(t, scopes...), retained), testCase.width, wideHeight)
			assertFits(t, content, testCase.width, wideHeight)

			rows := bodyLines(t, content)
			for index := range scopes {
				rowFor(t, rows, "P"+strconv.Itoa(index+1))
			}
			if !strings.Contains(rows[0], testCase.want) {
				t.Errorf("row %q loses the counts %q", rows[0], testCase.want)
			}
		})
	}
}

// TestLabelBudgetFallsBackToTheViewWidth pins the budget arithmetic of
// labelBudget directly: what the counts and the gap leave while the view can
// hold them, and the view itself once they cannot, so the identity RG-012 keeps
// first still renders and the shared body cut marks the row. A rendered case
// cannot reach the exactly-zero and negative remainders, because the layout
// choice sheds counts before the view runs out.
func TestLabelBudgetFallsBackToTheViewWidth(t *testing.T) {
	cases := []struct {
		name        string
		width       int
		countsWidth int
		want        int
	}{
		{name: "the counts leave the label a positive budget", width: 40, countsWidth: 10, want: 28},
		{name: "the gap and the counts spend the view exactly", width: 12, countsWidth: 10, want: 12},
		{name: "the counts alone exceed the view", width: 8, countsWidth: 10, want: 8},
		{name: "an unbounded width stays unbounded", width: -1, countsWidth: 10, want: -1},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if got := labelBudget(testCase.width, testCase.countsWidth); got != testCase.want {
				t.Errorf("labelBudget(%d, %d) = %d, want %d",
					testCase.width, testCase.countsWidth, got, testCase.want)
			}
		})
	}
}

// TestOverviewHoldsWideGraphemeLabelsInsideTheView guards RG-012 against
// byte-wise measurement on a rendered row: a path Scope's pattern is arbitrary
// UTF-8, so a wide-grapheme label does reach the Overview, and it is shortened
// on a cell boundary against the budget the chosen layout's counts leave rather
// than pushing the counts past the view.
func TestOverviewHoldsWideGraphemeLabelsInsideTheView(t *testing.T) {
	api := "acme/api"
	// Twelve wide runes: twenty-four rendered cells, thirty-six bytes.
	const segment = "推送提交推送提交推送提交"
	scopes := scopeSet(t, pathScope(t, api, segment))

	for _, width := range []int{narrowWidth, 60} {
		t.Run(strconv.Itoa(width), func(t *testing.T) {
			content := renderAt(t, scopedModel(t, scopes,
				evidenceFor(t, "member", api, 2, completeEvidence(t, segment+"/main.go"))),
				width, wideHeight)

			// assertFits holds every line to the view, and rowFor finds the row
			// by the Scope token RG-012 keeps first.
			assertFits(t, content, width, wideHeight)
			row := rowFor(t, bodyLines(t, content), "P1")
			label, _, _ := strings.Cut(row, rowGap)
			if !strings.Contains(label, shortenedMark) {
				t.Errorf("label %q is not shortened into the budget the counts leave", label)
			}
			counted := strings.TrimRight(row, " ")
			if !strings.HasSuffix(counted, "push") && !strings.HasSuffix(counted, "pushes") {
				t.Errorf("row %q does not end in the complete push count of its layout", row)
			}
		})
	}
}
