package tui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/fmueller/orgtop/internal/domain"
)

const noMatches = "No matching events in retained snapshot"

// filterScopes selects two overlapping path Scopes, P1 docs and P2 src, and the
// repository Scope R3.
func filterScopes(t *testing.T) domain.ScopeSet {
	t.Helper()
	return scopeSet(t,
		pathScope(t, "acme/api", "src"),
		pathScope(t, "acme/api", "docs"),
		domain.NewRepositoryScope(testRepository(t, "acme/web")),
	)
}

// filterEvidence returns nine retained events, newest first. P2 has four
// members and two unknown events. The event "neither" belongs to no Scope, so
// unfiltered Stream lists eight.
func filterEvidence(t *testing.T) []domain.EventEvidence {
	t.Helper()
	const api, web = "acme/api", "acme/web"
	src := completeEvidence(t, "src/main.go")
	docs := completeEvidence(t, "docs/readme.md")
	return []domain.EventEvidence{
		scopedEvidence(t, "web", web, time.Minute, src),
		scopedEvidence(t, "both", api, 2*time.Minute, completeEvidence(t, "src/main.go", "docs/readme.md")),
		scopedEvidence(t, "docs", api, 3*time.Minute, docs),
		scopedEvidence(t, "src-1", api, 4*time.Minute, src),
		scopedEvidence(t, "neither", api, 5*time.Minute, completeEvidence(t, "go.mod")),
		scopedEvidence(t, "undecided-1", api, 6*time.Minute, domain.FailedOutcome("upstream failed")),
		scopedEvidence(t, "src-2", api, 7*time.Minute, src),
		scopedEvidence(t, "src-3", api, 8*time.Minute, src),
		scopedEvidence(t, "undecided-2", api, 9*time.Minute, domain.FailedOutcome("upstream failed")),
	}
}

// listedEvents are the events unfiltered Stream lists, newest first.
var listedEvents = []string{"web", "both", "docs", "src-1", "undecided-1", "src-2", "src-3", "undecided-2"}

// srcEvents are the events of P2, the first Overview row, newest first.
var srcEvents = []string{"both", "src-1", "undecided-1", "src-2", "src-3", "undecided-2"}

// filterModel returns the sized Overview over the filter fixture.
func filterModel(t *testing.T, width, height int) Model {
	t.Helper()
	model := scopedModel(t, filterScopes(t), filterEvidence(t))
	model.state.LastSuccess = streamBase
	model, _ = apply(t, model, tea.WindowSizeMsg{Width: width, Height: height})
	return model
}

// refreshedWith completes one refresh that selected the Scopes.
func refreshedWith(t *testing.T, model Model, scopes domain.ScopeSet, retained []domain.EventEvidence) Model {
	t.Helper()
	message := refreshedMsg{polled: true, expansion: expansionResult{attempted: true}}
	message.expansion.outcome.Selection = exactSelection(scopes)
	message.evidence.retained = retained
	model, _ = apply(t, model, message)
	return model
}

// assertStreamLists checks that Stream lists exactly the events, by the
// description scopedEvidence gives them, and marks the focused one.
func assertStreamLists(t *testing.T, model Model, focused string, want ...string) {
	t.Helper()
	content := model.View().Content
	rows := eventRows(t, content)
	if len(rows) != len(want) {
		t.Fatalf("Stream lists %d events, want %v:\n%s", len(rows), want, content)
	}
	for index, id := range want {
		if !strings.HasSuffix(rows[index], "pushed "+id) {
			t.Errorf("row %d is %q, want the event %s", index, rows[index], id)
		}
	}
	if row := focusedStreamRow(t, content); !strings.HasSuffix(row, "pushed "+focused) {
		t.Errorf("focused row is %q, want the event %s", row, focused)
	}
}

// TestDrilldownOpensOneScopeAndReturns guards A-001.
func TestDrilldownOpensOneScopeAndReturns(t *testing.T) {
	names := repositoryNames(12)
	var retained []domain.EventEvidence
	for index, count := range []int{6, 5, 4, 4, 4, 4, 3, 3, 3, 2, 1, 1} {
		for event := range count {
			since := time.Duration(12*event+index) * time.Minute
			retained = append(retained, scopedEvidence(t, fmt.Sprintf("%02d/%d", index+1, event+1), names[index], since, domain.EvidenceOutcome{}))
		}
	}
	model := scopedModel(t, testScope(t, names...), retained)
	model.state.LastSuccess = streamBase
	model, _ = apply(t, model, tea.WindowSizeMsg{Width: wideWidth, Height: chromeLines + 5})
	model = scrolled(t, model, strings.Fields(strings.Repeat("down ", 8))...)
	overview := model.View().Content
	if got := focusedOverviewRow(t, model); got != 9 {
		t.Fatalf("the fixture focuses repository %d, want 9:\n%s", got, overview)
	}

	model = scrolled(t, model, "enter")
	assertStreamLists(t, model, "09/1", "09/1", "09/2", "09/3")

	model = scrolled(t, model, "enter")
	rowWithPrefix(t, detailRows(t, model.View().Content), "Event: 09/1")
	if content := model.View().Content; !strings.Contains(content, "STREAM*") {
		t.Errorf("the header does not mark the filter behind an open detail:\n%s", content)
	}
	model = scrolled(t, model, "esc")
	assertStreamLists(t, model, "09/1", "09/1", "09/2", "09/3")

	if got := scrolled(t, model, "esc").View().Content; got != overview {
		t.Errorf("esc returned to\n%s\nwant the Overview it left\n%s", got, overview)
	}
}

// TestDrilldownClosesAnOpenDetail guards FR-003 for a detail left open on an
// event the drilled Scope also lists.
func TestDrilldownClosesAnOpenDetail(t *testing.T) {
	model := scrolled(t, filterModel(t, wideWidth, wideHeight), "2", "down", "down", "down", "enter", "1", "enter")

	assertStreamLists(t, model, "both", srcEvents...)
}

// TestDrilldownAgreesWithTheRowCounts guards A-002: the list holds the row's
// activity plus its unknown events, and unknown membership keeps its mark.
func TestDrilldownAgreesWithTheRowCounts(t *testing.T) {
	model := filterModel(t, wideWidth, wideHeight)
	if row := focusedOverviewLine(t, model); !containsAll(row, []string{"P2", "4 activity", "2 unknown"}) {
		t.Fatalf("the fixture focuses %q, want P2 with 4 activity and 2 unknown", row)
	}

	model = scrolled(t, model, "enter")

	assertStreamLists(t, model, "both", srcEvents...)
	if got := strings.Count(model.View().Content, "unresolved"); got != 2 {
		t.Errorf("%d rows are marked unresolved, want 2:\n%s", got, model.View().Content)
	}
}

// TestDrilldownMakesFocusFollowItsScope guards A-003: `enter` counts as choosing
// the untouched first row.
func TestDrilldownMakesFocusFollowItsScope(t *testing.T) {
	const a, b, c = "acme/a", "acme/b", "acme/c"
	model, _ := apply(t, newModel(t, a, b, c), tea.WindowSizeMsg{Width: wideWidth, Height: wideHeight})
	model = scrolled(t, refreshedTo(t, model, a, b, c), "enter")

	model = scrolled(t, refreshedTo(t, model, b, c, a), "esc")

	if rows := bodyLines(t, model.View().Content); len(rows) != 3 || !strings.HasPrefix(rows[2], "> ") || !strings.Contains(rows[2], a) {
		t.Errorf("esc returned to\n%s\nwant the drilled Scope %s focused in row 3", model.View().Content, a)
	}
}

// TestEnterWithoutAFocusedScopeStaysInOverview guards FR-003 and A-003.
func TestEnterWithoutAFocusedScopeStaysInOverview(t *testing.T) {
	sized, _ := apply(t, newModel(t, "acme/a"), tea.WindowSizeMsg{Width: wideWidth, Height: wideHeight})
	failed := sized
	failed.state.Freshness = FreshnessError
	for name, model := range map[string]Model{
		"loading":         sized,
		"error":           failed,
		"empty selection": refreshedTo(t, refreshedTo(t, sized, "acme/a")),
	} {
		t.Run(name, func(t *testing.T) {
			before := model.View().Content
			if after := scrolled(t, model, "enter").View().Content; after != before {
				t.Errorf("enter changed the render to\n%s\nwant\n%s", after, before)
			}
		})
	}
}

// TestLeavingAFilteredStreamListsEverything guards A-007 and FR-004: every way
// out clears the filter, and the focused event keeps its focus.
func TestLeavingAFilteredStreamListsEverything(t *testing.T) {
	for _, keystrokes := range []string{"3 2", "1 2", "tab tab tab", "esc 2"} {
		t.Run(keystrokes, func(t *testing.T) {
			model := scrolled(t, filterModel(t, wideWidth, wideHeight), "enter", "down", "down", "down")
			assertStreamLists(t, model, "src-2", srcEvents...)

			model = scrolled(t, model, strings.Fields(keystrokes)...)

			assertStreamLists(t, model, "src-2", listedEvents...)
			if content := model.View().Content; strings.Contains(content, "STREAM*") || !strings.Contains(content, "showing 8 events (retained)") {
				t.Errorf("unfiltered Stream does not read as in v0.2.0:\n%s", content)
			}
		})
	}
}

// TestFilteredStreamMovesOverItsOwnRows guards FR-003 and A-009: focus, window,
// and header range count the filtered list, not the full one behind it. Pressing
// `2` there does not leave Stream, so it keeps the filter.
func TestFilteredStreamMovesOverItsOwnRows(t *testing.T) {
	model := scrolled(t, filterModel(t, wideWidth, chromeLines+4), "enter", "2", "pgdown", "pgdown", "pgdown")
	content := model.View().Content
	if row := focusedStreamRow(t, content); !strings.HasSuffix(row, "pushed undecided-2") {
		t.Errorf("focused row is %q, want the last match", row)
	}
	if !strings.Contains(content, "events 5-6 of 6") {
		t.Errorf("the header does not count the filtered rows:\n%s", content)
	}

	model = refreshedWith(t, model, filterScopes(t), filterEvidence(t)[:4])
	assertStreamLists(t, model, "src-1", "both", "src-1")
}

// TestLeavingAFilteredStreamKeepsTheFocusVisible guards FR-004 where the focused
// event lies below the first window of the full list.
func TestLeavingAFilteredStreamKeepsTheFocusVisible(t *testing.T) {
	model := scrolled(t, filterModel(t, wideWidth, chromeLines+4), "enter", "pgdown", "pgdown", "1", "2")

	if row := focusedStreamRow(t, model.View().Content); !strings.HasSuffix(row, "pushed src-3") {
		t.Errorf("focused row is %q, want the event src-3", row)
	}
}

// TestLeavingAFilteredStreamKeepsItsDetailOpen guards FR-004: detail survives a
// view switch, with the unfiltered list behind it.
func TestLeavingAFilteredStreamKeepsItsDetailOpen(t *testing.T) {
	model := scrolled(t, filterModel(t, wideWidth, wideHeight), "enter", "down", "enter", "3", "2")
	rowWithPrefix(t, detailRows(t, model.View().Content), "Event: src-1")

	// The second esc has nothing to undo.
	model = scrolled(t, model, "esc", "esc")

	assertStreamLists(t, model, "src-1", listedEvents...)
}

// TestFilteredStreamIsNeverHidden guards A-006 at the sizes it names.
func TestFilteredStreamIsNeverHidden(t *testing.T) {
	const coverage = "6 of 8 events · P2 acme/api:src/**"
	cases := []struct {
		name          string
		width, height int
		// wantAbove is what the lines above the first event row start with.
		wantAbove []string
	}{
		{name: "40x10", width: narrowWidth, height: narrowHeight, wantAbove: []string{coverage, "  age"}},
		{name: "20x3", width: 20, height: 3},
		{name: "one body row", width: wideWidth, height: chromeLines + 1},
		{name: "two body rows", width: wideWidth, height: chromeLines + 2, wantAbove: []string{coverage}},
		{name: "narrowest complete label", width: 7, height: narrowHeight, wantAbove: []string{"6 of 8…", "  age"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			model := scrolled(t, filterModel(t, testCase.width, testCase.height), "enter")
			content := model.View().Content
			assertFits(t, content, testCase.width, testCase.height)
			if header, _, _ := strings.Cut(ansi.Strip(content), "\n"); !strings.Contains(header, "STREAM*") {
				t.Errorf("header %q does not mark the filter", header)
			}
			lines := bodyLines(t, content)
			if len(lines) <= len(testCase.wantAbove) {
				t.Fatalf("no event row below %v:\n%s", testCase.wantAbove, content)
			}
			for index, want := range testCase.wantAbove {
				if !strings.HasPrefix(lines[index], want) {
					t.Errorf("body line %d is %q, want %q", index, lines[index], want)
				}
			}
			if row := lines[len(testCase.wantAbove)]; !strings.HasPrefix(row, "> ") {
				t.Errorf("body line %d is %q, want the focused event", len(testCase.wantAbove), row)
			}

			cleared := scrolled(t, model, "esc", "2").View().Content
			if strings.Contains(cleared, "STREAM*") || !strings.Contains(cleared, "STREAM") {
				t.Errorf("the header still marks a cleared filter:\n%s", cleared)
			}
		})
	}
}

// TestFilteredCoverageShortensItsScopeFirst guards FR-006: the label shortens
// down to its token before the rest of the line is cut.
func TestFilteredCoverageShortensItsScopeFirst(t *testing.T) {
	for width, want := range map[int]string{
		51: "6 of 8 events · P2 acme/api:src/** · newest 9 of 12",
		50: "6 of 8 events · P2 acme/ap…src/** · newest 9 of 12",
		35: "6 of 8 events · P2 · newest 9 of 12",
		30: "6 of 8 events · P2 · newest 9…",
	} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			model := filterModel(t, width, wideHeight)
			model.state.Scoped = domain.NewRetainedSnapshot(filterScopes(t), filterEvidence(t), true, domain.SnapshotCoverage{Total: 12, Retained: 9})

			if got := bodyLines(t, scrolled(t, model, "enter").View().Content)[0]; got != want {
				t.Errorf("coverage is %q, want %q", got, want)
			}
		})
	}
}

// TestFilteredCoverageEscapesItsScope guards FR-006: a control character in a
// pattern reaches the terminal only as its visible escape.
func TestFilteredCoverageEscapesItsScope(t *testing.T) {
	scopes := scopeSet(t, pathScope(t, "acme/api", "a\u202eb"))
	model := scopedModel(t, scopes, []domain.EventEvidence{
		scopedEvidence(t, "bidi", "acme/api", time.Minute, completeEvidence(t, "a\u202eb/main.go")),
	})
	model, _ = apply(t, model, tea.WindowSizeMsg{Width: wideWidth, Height: wideHeight}, press("enter"))

	if got, want := bodyLines(t, model.View().Content)[0], `1 of 1 event · P1 acme/api:a\u{202E}b/**`; got != want {
		t.Errorf("coverage is %q, want %q", got, want)
	}
}

// TestFilterWithoutMatches guards FR-006: no match is stated apart from an empty
// snapshot, below the loading and error states.
func TestFilterWithoutMatches(t *testing.T) {
	scopes := testScope(t, "acme/busy", "acme/quiet")
	retained := evidenceFor(t, "busy", "acme/busy", 3, domain.EvidenceOutcome{})
	drill := func(height int) Model {
		model, _ := apply(t, scopedModel(t, scopes, retained), tea.WindowSizeMsg{Width: wideWidth, Height: height})
		return scrolled(t, model, "down", "enter")
	}

	for height, want := range map[int][]string{
		chromeLines + 1: {noMatches},
		chromeLines + 2: {"0 of 3 events · R2 acme/quiet", noMatches},
		wideHeight:      {"0 of 3 events · R2 acme/quiet", noMatches},
	} {
		model := drill(height)
		content := model.View().Content
		assertFits(t, content, wideWidth, height)
		if !strings.Contains(content, "STREAM*") {
			t.Errorf("at height %d the header does not mark the filter:\n%s", height, content)
		}
		if got := bodyLines(t, content); !slices.Equal(got, want) {
			t.Errorf("at height %d the body is %q, want %q", height, got, want)
		}
		if entered := scrolled(t, model, "down", "enter").View().Content; entered != content {
			t.Errorf("enter without a match changed the render to\n%s", entered)
		}
	}
	if content := drill(chromeLines).View().Content; strings.Contains(content, "events 0 shown") {
		t.Errorf("without a body the header counts events that do not match:\n%s", content)
	}
	// A filter needs a snapshot, so only a direct assignment reaches these states.
	for freshness, want := range map[Freshness]string{
		FreshnessLoading: "Loading recent events…",
		FreshnessError:   "Recent events are unavailable",
	} {
		model := drill(wideHeight)
		model.state.Freshness = freshness
		if got := bodyLines(t, model.View().Content); len(got) != 1 || got[0] != want {
			t.Errorf("the %s body is %q, want only %q", freshness.Marker(), got, want)
		}
	}
}

// TestRefreshUnderAFilter guards A-009 and NFR-002: keys work while a refresh is
// pending, and its snapshot is filtered too.
func TestRefreshUnderAFilter(t *testing.T) {
	scopes, retained := filterScopes(t), filterEvidence(t)
	model, _ := apply(t, filterModel(t, wideWidth, wideHeight), refreshedMsg{polled: true, evidence: evidenceResult{retained: retained}}, refreshDueMsg{})
	if !model.pending {
		t.Fatal("the fixture has no pending refresh")
	}
	model = scrolled(t, model, "down", "up", "enter")
	assertStreamLists(t, model, "both", srcEvents...)

	// An open detail follows its event to its new row.
	model = scrolled(t, model, "enter")
	newer := scopedEvidence(t, "src-0", "acme/api", 0, completeEvidence(t, "src/main.go"))
	model = refreshedWith(t, model, scopes, append([]domain.EventEvidence{newer}, retained[:4]...))
	model = scrolled(t, model, "esc")
	assertStreamLists(t, model, "both", "src-0", "both", "src-1")
	if got, want := coverageLine(t, model.View().Content), "3 of 5 events · P2 acme/api:src/**"; got != want {
		t.Errorf("refreshed coverage is %q, want %q", got, want)
	}

	// The open event leaves the Scope but stays in the snapshot.
	model = scrolled(t, model, "enter")
	rowWithPrefix(t, detailRows(t, model.View().Content), "Event: both")
	moved := append([]domain.EventEvidence{newer}, retained[:4]...)
	moved[2].Outcome = completeEvidence(t, "docs/readme.md")
	model = refreshedWith(t, model, scopes, moved)
	assertStreamLists(t, model, "src-1", "src-0", "src-1")

	model = refreshedWith(t, model, testScope(t, "acme/web"), retained[:1])
	if got, want := bodyLines(t, model.View().Content), []string{"0 of 1 event · acme/api:src/**", noMatches}; !slices.Equal(got, want) {
		t.Errorf("after the Scope left the selection the body is %q, want %q", got, want)
	}
	narrow := model
	narrow.state.Scoped = domain.NewRetainedSnapshot(testScope(t, "acme/web"), retained[:1], true, domain.SnapshotCoverage{Total: 12, Retained: 1})
	if got, want := bodyLines(t, renderAt(t, narrow, narrowWidth, narrowHeight))[0], "0 of 1 event · acme/api:src/** · newest…"; got != want {
		t.Errorf("narrow coverage is %q, want the Scope still named as in %q", got, want)
	}
	model = scrolled(t, model, "esc")
	if line := focusedOverviewLine(t, model); !strings.Contains(line, "acme/web") {
		t.Errorf("esc focuses %q, want the remaining Overview row:\n%s", line, model.View().Content)
	}
}

// TestFootersNameTheFilterKeys guards FR-006's footer priorities.
func TestFootersNameTheFilterKeys(t *testing.T) {
	cases := []struct {
		width                                  int
		wantOverview, wantList, wantUnfiltered string
	}{
		{
			width:          160,
			wantOverview:   "1 overview · 2 stream · 3 rain · tab switch · up/down focus · pgup/pgdn page · enter events · q quit",
			wantList:       "1 overview · 2 stream · 3 rain · tab switch · up/down focus · pgup/pgdn page · enter detail · c category · a actor · p PR · esc back · q quit",
			wantUnfiltered: "1 overview · 2 stream · 3 rain · tab switch · up/down focus · pgup/pgdn page · enter detail · c category · a actor · p PR · q quit",
		},
		{
			width:          120,
			wantOverview:   "1 overview · 2 stream · 3 rain · tab switch · up/down focus · pgup/pgdn page · enter events · q quit",
			wantList:       "1/2/3/tab switch · up/down focus · pgup/pgdn page · enter detail · c category · a actor · p PR · esc back · q quit",
			wantUnfiltered: "1/2/3/tab switch · up/down focus · pgup/pgdn page · enter detail · c category · a actor · p PR · q quit",
		},
		{
			width:          100,
			wantOverview:   "1 overview · 2 stream · 3 rain · tab switch · up/down focus · pgup/pgdn page · enter events · q quit",
			wantList:       "1/2/3/tab switch · enter detail · c/a/p narrow · esc back · q quit",
			wantUnfiltered: "1/2/3/tab switch · enter detail · c/a/p narrow · q quit",
		},
		{
			width:          80,
			wantOverview:   "1/2/3/tab switch · up/down focus · pgup/pgdn page · enter events · q quit",
			wantList:       "1/2/3/tab switch · enter detail · c/a/p narrow · esc back · q quit",
			wantUnfiltered: "1/2/3/tab switch · enter detail · c/a/p narrow · q quit",
		},
		{
			width:          60,
			wantOverview:   "1/2/3/tab switch · up/down focus · enter events · q quit",
			wantList:       "enter detail · q quit",
			wantUnfiltered: "1/2/3/tab switch · enter detail · c/a/p narrow · q quit",
		},
		{
			width:          40,
			wantOverview:   "1/2/3/tab switch · enter events · q quit",
			wantList:       "enter detail · q quit",
			wantUnfiltered: "enter detail · q quit",
		},
		{
			width:          21,
			wantOverview:   "enter events · q quit",
			wantList:       "enter detail · q quit",
			wantUnfiltered: "enter detail · q quit",
		},
		{width: 20, wantOverview: quitHint, wantList: quitHint, wantUnfiltered: quitHint},
	}
	for _, testCase := range cases {
		t.Run(fmt.Sprint(testCase.width), func(t *testing.T) {
			model := filterModel(t, testCase.width, wideHeight)
			if got := ansi.Strip(footerOf(t, model.View().Content)); got != testCase.wantOverview {
				t.Errorf("Overview footer is %q, want %q", got, testCase.wantOverview)
			}
			if got := ansi.Strip(footerOf(t, scrolled(t, model, "enter").View().Content)); got != testCase.wantList {
				t.Errorf("filtered Stream footer is %q, want %q", got, testCase.wantList)
			}
			if got := ansi.Strip(footerOf(t, scrolled(t, model, "2").View().Content)); got != testCase.wantUnfiltered {
				t.Errorf("unfiltered Stream footer is %q, want %q", got, testCase.wantUnfiltered)
			}
		})
	}

	detail := scrolled(t, filterModel(t, 80, wideHeight), "enter", "enter")
	if got, want := ansi.Strip(footerOf(t, detail.View().Content)), "1/2/3/tab switch · up/down scroll · pgup/pgdn page · esc back · q quit"; got != want {
		t.Errorf("detail footer under a filter is %q, want %q", got, want)
	}
}
