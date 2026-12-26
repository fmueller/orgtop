package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/fmueller/orgtop/internal/domain"
)

// conditionEvidence returns seven events, newest first. Drilldown on the first
// Overview row, P1 acme/api:src/**, lists all but the last. The review "web-42"
// shares its number with acme/api #42.
func conditionEvidence(t *testing.T) []domain.EventEvidence {
	t.Helper()
	event := func(id, repository string, minute int, actor string, category domain.Category, kind domain.EntityKind, ref string) domain.EventEvidence {
		evidence := scopedEvidence(t, id, repository, time.Duration(minute)*time.Minute, completeEvidence(t, "src/main.go"))
		evidence.Event.Actor, evidence.Event.Category = actor, category
		evidence.Event.EntityKind, evidence.Event.EntityRef = kind, ref
		return evidence
	}
	const api, pullRequest = "acme/api", domain.EntityPullRequest
	return []domain.EventEvidence{
		event("bob-42", api, 1, "bob", domain.CategoryReview, pullRequest, "#42"),
		event("alice-42", api, 2, "alice", domain.CategoryReview, pullRequest, "#42"),
		event("push", api, 3, "alice", domain.CategoryPush, domain.EntityCommit, "0a1b2c3"),
		event("alice-43", api, 4, "Alice", domain.CategoryReview, pullRequest, "#43"),
		event("opened-42", api, 5, "alice", domain.CategoryPullRequest, pullRequest, "#42"),
		event("anonymous", api, 6, "", domain.CategoryPullRequest, pullRequest, ""),
		event("web-42", "acme/web", 7, "alice", domain.CategoryReview, pullRequest, "#42"),
	}
}

func conditionScopes(t *testing.T) domain.ScopeSet {
	t.Helper()
	return scopeSet(t, pathScope(t, "acme/api", "src"), domain.NewRepositoryScope(testRepository(t, "acme/web")))
}

// conditionModel returns the sized Overview over the condition fixture.
func conditionModel(t *testing.T, width, height int) Model {
	t.Helper()
	model := scopedModel(t, conditionScopes(t), conditionEvidence(t))
	model.state.LastSuccess = streamBase
	model, _ = apply(t, model, tea.WindowSizeMsg{Width: width, Height: height})
	return model
}

// pressed applies space-separated keystrokes.
func pressed(t *testing.T, model Model, keystrokes string) Model {
	t.Helper()
	return scrolled(t, model, strings.Fields(keystrokes)...)
}

// allConditions drills into P1 and narrows it to alice's review of #42.
const allConditions = "enter c c c down a p"

// TestConditionsCombineAndClear guards A-004 and FR-004's focus rule.
func TestConditionsCombineAndClear(t *testing.T) {
	const scope = " of 7 events · P1 acme/api:src/**"
	cases := []struct {
		name, keystrokes string
		coverage         string
		focused          string
		want             []string
	}{
		{name: "category", keystrokes: "enter c c c", coverage: "3" + scope + " · review", focused: "bob-42", want: []string{"bob-42", "alice-42", "alice-43"}},
		{name: "actor joins", keystrokes: "enter c c c down a", coverage: "2" + scope + " · review · by alice", focused: "alice-42", want: []string{"alice-42", "alice-43"}},
		{name: "pull request joins", keystrokes: allConditions, coverage: "1" + scope + " · review · by alice · acme/api #42", focused: "alice-42", want: []string{"alice-42"}},
		{name: "p clears its own", keystrokes: allConditions + " p", coverage: "2" + scope + " · review · by alice", focused: "alice-42", want: []string{"alice-42", "alice-43"}},
		{name: "a clears its own", keystrokes: allConditions + " a", coverage: "2" + scope + " · review · acme/api #42", focused: "alice-42", want: []string{"bob-42", "alice-42"}},
		{name: "c clears its own", keystrokes: allConditions + " c c c", coverage: "2" + scope + " · by alice · acme/api #42", focused: "alice-42", want: []string{"alice-42", "opened-42"}},
		{name: "esc closes detail first", keystrokes: allConditions + " enter esc", coverage: "1" + scope + " · review · by alice · acme/api #42", focused: "alice-42", want: []string{"alice-42"}},
		{name: "esc clears all three", keystrokes: allConditions + " esc", coverage: "6" + scope, focused: "alice-42", want: []string{"bob-42", "alice-42", "push", "alice-43", "opened-42", "anonymous"}},
		{name: "focus moves to the newest match", keystrokes: "enter c c down c", coverage: "3" + scope + " · review", focused: "bob-42", want: []string{"bob-42", "alice-42", "alice-43"}},
		{name: "no Scope", keystrokes: "2 down p", coverage: "3 of 7 events · acme/api #42", focused: "alice-42", want: []string{"bob-42", "alice-42", "opened-42"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			model := pressed(t, conditionModel(t, wideWidth, wideHeight), testCase.keystrokes)

			assertStreamLists(t, model, testCase.focused, testCase.want...)
			if got := coverageLine(t, model.View().Content); got != testCase.coverage {
				t.Errorf("coverage is %q, want %q", got, testCase.coverage)
			}
			if !strings.Contains(model.View().Content, "STREAM*") {
				t.Errorf("the header does not mark the filter:\n%s", model.View().Content)
			}
		})
	}

	model := conditionModel(t, wideWidth, wideHeight)
	if model = pressed(t, model, allConditions+" esc esc"); model.mode != ModeOverview {
		t.Errorf("the second esc left the view at %s, want Overview", model.mode.Label())
	}
}

// TestCategoryStepsThroughEveryCategory guards FR-005's order.
func TestCategoryStepsThroughEveryCategory(t *testing.T) {
	model := pressed(t, conditionModel(t, wideWidth, wideHeight), "2")
	unfiltered := model.View().Content
	for _, want := range []string{"push", "pull request", "review", "comment", "other"} {
		model = pressed(t, model, "c")
		if got := bodyLines(t, model.View().Content)[0]; !strings.HasSuffix(got, "of 7 events · "+want) {
			t.Errorf("coverage is %q, want the category %q", got, want)
		}
	}
	if got := pressed(t, model, "c").View().Content; got != unfiltered {
		t.Errorf("stepping past the last category rendered\n%s\nwant\n%s", got, unfiltered)
	}
}

// TestEscWithoutAScopeStaysInStream guards FR-004: there is no Scope step to
// undo. Leaving Stream clears the conditions as well.
func TestEscWithoutAScopeStaysInStream(t *testing.T) {
	model := pressed(t, conditionModel(t, wideWidth, wideHeight), "2 down")
	unfiltered := model.View().Content

	for _, keystrokes := range []string{"a p esc", "a p esc esc", "a 1 2"} {
		if got := pressed(t, model, keystrokes).View().Content; got != unfiltered {
			t.Errorf("%q rendered\n%s\nwant unfiltered Stream with its focus\n%s", keystrokes, got, unfiltered)
		}
	}
}

// TestConditionKeysStayInTheirPlace guards A-005 and A-008: a key without
// something to act on changes nothing on screen.
func TestConditionKeysStayInTheirPlace(t *testing.T) {
	overview := conditionModel(t, wideWidth, wideHeight)
	list := pressed(t, overview, "2")
	loading, failed := list, list
	loading.state.Freshness, failed.state.Freshness = FreshnessLoading, FreshnessError
	cases := []struct {
		name  string
		model Model
		keys  []string
	}{
		{name: "Overview", model: overview, keys: []string{"c", "a", "p"}},
		{name: "detail", model: pressed(t, list, "enter"), keys: []string{"c", "a", "p"}},
		{name: "loading", model: loading, keys: []string{"c", "a", "p"}},
		{name: "error", model: failed, keys: []string{"c", "a", "p"}},
		{name: "push", model: pressed(t, list, "down down"), keys: []string{"p"}},
		{name: "pull request without an actor and number", model: pressed(t, list, "down down down down down"), keys: []string{"a", "p"}},
		{name: "no match", model: pressed(t, list, "c c c c"), keys: []string{"a", "p", "enter"}},
	}
	for _, testCase := range cases {
		before := testCase.model.View().Content
		for _, key := range testCase.keys {
			if after := pressed(t, testCase.model, key).View().Content; after != before {
				t.Errorf("%s: %q changed the render to\n%s\nwant\n%s", testCase.name, key, after, before)
			}
		}
	}

	noMatch := bodyLines(t, pressed(t, list, "c c c c").View().Content)
	if want := []string{"0 of 7 events · comment", noMatches}; !slices.Equal(noMatch, want) {
		t.Errorf("without a comment the body is %q, want %q", noMatch, want)
	}

	// Rain has nothing to pause before a refresh published a snapshot.
	rain := pressed(t, refreshedWith(t, overview, conditionScopes(t), conditionEvidence(t)), "3 c a p")
	if !rain.rain.paused {
		t.Error("p does not pause Rain")
	}
	if content := pressed(t, rain, "2").View().Content; strings.Contains(content, "STREAM*") {
		t.Errorf("keys pressed in Rain filtered Stream:\n%s", content)
	}
}

// TestRefreshUnderConditions guards A-009 for conditions other than the Scope.
func TestRefreshUnderConditions(t *testing.T) {
	scopes, retained := conditionScopes(t), conditionEvidence(t)
	model := pressed(t, conditionModel(t, wideWidth, wideHeight), "2 down a p enter")
	rowWithPrefix(t, detailRows(t, model.View().Content), "Event: alice-42")

	// The open event leaves the snapshot, so its detail closes.
	model = refreshedWith(t, model, scopes, slices.Delete(slices.Clone(retained), 1, 2))
	assertStreamLists(t, model, "opened-42", "opened-42")
	if got, want := coverageLine(t, model.View().Content), "1 of 6 events · by alice · acme/api #42"; got != want {
		t.Errorf("refreshed coverage is %q, want %q", got, want)
	}

	// Conditions outlive their last match, and their keys still clear them.
	model = refreshedWith(t, model, scopes, retained[:1])
	if got, want := bodyLines(t, model.View().Content), []string{"0 of 1 event · by alice · acme/api #42", noMatches}; !slices.Equal(got, want) {
		t.Errorf("without a match the body is %q, want %q", got, want)
	}
	assertStreamLists(t, pressed(t, model, "a"), "bob-42", "bob-42")
	if got, want := bodyLines(t, pressed(t, model, "p").View().Content)[0], "0 of 1 event · by alice"; got != want {
		t.Errorf("p left the coverage %q, want %q", got, want)
	}
}

// TestCombinedCoverageShortensItsScopeFirst guards FR-006: the other conditions
// keep their text until the Scope label is down to its token.
func TestCombinedCoverageShortensItsScopeFirst(t *testing.T) {
	for width, want := range map[int]string{
		85: "1 of 7 events · P1 acme/api:src/** · review · by alice · acme/api #42 · newest 7 of 9",
		84: "1 of 7 events · P1 acme/ap…src/** · review · by alice · acme/api #42 · newest 7 of 9",
		69: "1 of 7 events · P1 · review · by alice · acme/api #42 · newest 7 of 9",
		68: "1 of 7 events · P1 · review · by alice · acme/api #42 · newest 7 of…",
		40: "1 of 7 events · P1 · review · by alice …",
	} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			model := conditionModel(t, width, wideHeight)
			model.state.Scoped = domain.NewRetainedSnapshot(conditionScopes(t), conditionEvidence(t), true, domain.SnapshotCoverage{Total: 9, Retained: 7})

			if got := bodyLines(t, pressed(t, model, allConditions).View().Content)[0]; got != want {
				t.Errorf("coverage is %q, want %q", got, want)
			}
		})
	}
}

// TestDroppedScopeCoverageShortensItsLabelFirst guards FR-006 and A-009: a Scope
// that left the selection has no token, so its label shortens to a minimum that
// still names it, and only then are the other conditions cut.
func TestDroppedScopeCoverageShortensItsLabelFirst(t *testing.T) {
	const long = "acme/platform-services-monorepo-with-a-long-name"
	review := scopedEvidence(t, "review", long, time.Minute, domain.EvidenceOutcome{})
	review.Event.Actor, review.Event.Category = "alice", domain.CategoryReview
	review.Event.EntityKind, review.Event.EntityRef = domain.EntityPullRequest, "#42"
	model := scopedModel(t, testScope(t, long, "acme/web"), []domain.EventEvidence{review})
	model, _ = apply(t, model, tea.WindowSizeMsg{Width: wideWidth, Height: wideHeight})
	model = pressed(t, model, "enter c c c a p")
	model = refreshedWith(t, model, testScope(t, "acme/web"), evidenceFor(t, "web", "acme/web", 1, domain.EvidenceOutcome{}))

	for width, want := range map[int]string{
		138: "0 of 1 event · " + long + " · review · by alice · " + long + " #42",
		137: "0 of 1 event · acme/platform-services-…norepo-with-a-long-name · review · by alice · " + long + " #42",
		102: "0 of 1 event · acme/p…-name · review · by alice · " + long + " #42",
		101: "0 of 1 event · acme/p…-name · review · by alice · " + long + " #…",
		70:  "0 of 1 event · acme/p…-name · review · by alice · acme/platform-servi…",
	} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			if got := bodyLines(t, renderAt(t, model, width, wideHeight))[0]; got != want {
				t.Errorf("coverage is %q, want %q", got, want)
			}
		})
	}
}

// TestCoverageEscapesTheActor guards FR-006: a control character in an actor
// reaches the terminal only as its visible escape.
func TestCoverageEscapesTheActor(t *testing.T) {
	evidence := scopedEvidence(t, "hostile", "acme/web", time.Minute, domain.EvidenceOutcome{})
	evidence.Event.Actor = "\u0301a\x1b[31m\u202eb"
	model := scopedModel(t, conditionScopes(t), []domain.EventEvidence{evidence})
	model, _ = apply(t, model, tea.WindowSizeMsg{Width: wideWidth, Height: wideHeight})

	if got, want := bodyLines(t, pressed(t, model, "2 a").View().Content)[0], `1 of 1 event · by \u{301}a\u{1B}[31m\u{202E}b`; got != want {
		t.Errorf("coverage is %q, want %q", got, want)
	}
}
