package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/fmueller/orgtop/internal/domain"
)

// focusedOverviewLine returns the only body line carrying the focus marker of
// the model's character set, or an empty string when none does.
func focusedOverviewLine(t *testing.T, model Model) string {
	t.Helper()
	marker := ">"
	if model.charset == charsetUTF8 {
		marker = "▸"
	}
	focused := ""
	for _, line := range bodyLines(t, model.View().Content) {
		if !strings.HasPrefix(line, marker) {
			continue
		}
		if focused != "" {
			t.Fatalf("overview marks more than one line:\n%s", model.View().Content)
		}
		focused = line
	}
	return focused
}

// focusedOverviewRow returns the one-based numbered repository in focus.
func focusedOverviewRow(t *testing.T, model Model) int {
	t.Helper()
	line := focusedOverviewLine(t, model)
	for position := 1; position <= scrollRepositories; position++ {
		if strings.Contains(line, fmt.Sprintf("repo-%02d", position)) {
			return position
		}
	}
	t.Fatalf("focused line %q names no numbered repository:\n%s", line, model.View().Content)
	return 0
}

// refreshedTo completes one refresh whose expansion selected the repositories
// and whose activity ranks them in the given order.
func refreshedTo(t *testing.T, model Model, names ...string) Model {
	t.Helper()
	message := refreshedMsg{polled: true, expansion: expansionResult{attempted: true}}
	if len(names) > 0 {
		scopes := testScope(t, names...)
		message.expansion.outcome.Selection = exactSelection(scopes)
		for index, name := range names {
			message.evidence.retained = append(message.evidence.retained,
				evidenceFor(t, name, name, len(names)-index, domain.EvidenceOutcome{})...)
		}
	}
	model, _ = apply(t, model, message)
	return model
}

// quietOverviewModel returns a sized model whose Scopes all have no activity.
func quietOverviewModel(t *testing.T, bodyHeight int) Model {
	t.Helper()
	names := repositoryNames(scrollRepositories)
	model := publishSnapshot(newModel(t, names...), testScope(t, names...), nil)
	model, _ = apply(t, model, tea.WindowSizeMsg{Width: wideWidth, Height: bodyHeight + chromeLines})
	return model
}

// TestOverviewFocusAcrossRefreshes guards FR-002 and A-003: untouched focus
// belongs to the first row, moved focus to its Scope.
func TestOverviewFocusAcrossRefreshes(t *testing.T) {
	const a, b, c = "acme/a", "acme/b", "acme/c"
	cases := []struct {
		name       string
		keystrokes []string
		refreshes  [][]string
		want       string
	}{
		{name: "untouched focus stays on row 1", refreshes: [][]string{{c, a, b}}, want: c},
		{name: "a key that cannot move leaves focus untouched", keystrokes: []string{"up", "pgup"}, refreshes: [][]string{{c, a, b}}, want: c},
		{name: "moved focus follows its Scope to row 1", keystrokes: []string{"down", "down"}, refreshes: [][]string{{c, a, b}}, want: c},
		{name: "focus moved back to row 1 follows its Scope", keystrokes: []string{"down", "up"}, refreshes: [][]string{{b, c, a}}, want: a},
		{name: "a removed last row focuses the new last row", keystrokes: []string{"pgdown"}, refreshes: [][]string{{a, b}}, want: b},
		{name: "a removed middle row focuses the Scope at its number", keystrokes: []string{"down"}, refreshes: [][]string{{a, c}}, want: c},
		{name: "focus follows the Scope that replaced a removed one", keystrokes: []string{"down"}, refreshes: [][]string{{a, c}, {c, a}}, want: c},
		{name: "an empty selection has no focus", keystrokes: []string{"down"}, refreshes: [][]string{{}}},
		{name: "focus outlasts an empty selection", keystrokes: []string{"down", "down"}, refreshes: [][]string{{}, {a, c, b}}, want: c},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			model, _ := apply(t, newModel(t, a, b, c), tea.WindowSizeMsg{Width: wideWidth, Height: wideHeight})
			model = scrolled(t, refreshedTo(t, model, a, b, c), testCase.keystrokes...)
			for _, names := range testCase.refreshes {
				model = refreshedTo(t, model, names...)
			}

			focused := focusedOverviewLine(t, model)
			if testCase.want == "" && focused != "" {
				t.Errorf("focused line is %q, want none", focused)
			}
			if !strings.Contains(focused, testCase.want) {
				t.Errorf("focused line is %q, want the Scope %s:\n%s", focused, testCase.want, model.View().Content)
			}
		})
	}
}

// TestOverviewRefreshKeepsTheFollowedScopeVisible guards FR-002 for a Scope that
// a reorder moves out of the window.
func TestOverviewRefreshKeepsTheFollowedScopeVisible(t *testing.T) {
	names := repositoryNames(scrollRepositories)
	model, _ := apply(t, newModel(t, names...), tea.WindowSizeMsg{Width: wideWidth, Height: scrollTerminalHeight})
	model = scrolled(t, refreshedTo(t, model, names...), "down")

	moved := append(append([]string{names[0]}, names[2:]...), names[1])
	model = refreshedTo(t, model, moved...)

	if got := focusedOverviewRow(t, model); got != 2 {
		t.Errorf("focus is on repository %d, want the followed repository 2", got)
	}
}

func TestOverviewWithoutScopeRowsHasNoFocus(t *testing.T) {
	for _, freshness := range []Freshness{FreshnessLoading, FreshnessError} {
		model := newModel(t, "acme/backend")
		model.state.Freshness = freshness
		model, _ = apply(t, model, tea.WindowSizeMsg{Width: wideWidth, Height: wideHeight})
		if focused := focusedOverviewLine(t, scrolled(t, model, "down")); focused != "" {
			t.Errorf("the %s state marks %q, want no focus", freshness.Marker(), focused)
		}
	}
}

// TestOverviewQuietLineYieldsToTheFocusedScope guards FR-002: the line above
// quiet rows never takes focus, returns with the first Scope, and gives a
// one-row body up to it.
func TestOverviewQuietLineYieldsToTheFocusedScope(t *testing.T) {
	away := strings.Fields(strings.Repeat("down ", 10))
	back := strings.Fields(strings.Repeat("up ", 10))

	for _, bodyHeight := range []int{1, 2, scrollBodyHeight} {
		t.Run(fmt.Sprintf("body of %d", bodyHeight), func(t *testing.T) {
			model := quietOverviewModel(t, bodyHeight)
			wantLine := bodyHeight >= 2
			assertFirst := func(state string, model Model) {
				if got := focusedOverviewRow(t, model); got != 1 {
					t.Errorf("%s focus is on repository %d, want 1", state, got)
				}
				if got := strings.Contains(model.View().Content, noRecentActivity); got != wantLine {
					t.Errorf("%s render shows the quiet line: %t, want %t:\n%s", state, got, wantLine, model.View().Content)
				}
			}
			assertFirst("initial", model)

			moved := scrolled(t, model, away...)
			if got := focusedOverviewRow(t, moved); got != 11 {
				t.Errorf("focus is on repository %d after ten rows down, want 11", got)
			}
			if strings.Contains(moved.View().Content, noRecentActivity) {
				t.Errorf("the quiet line stays above a scrolled window:\n%s", moved.View().Content)
			}
			assertFirst("returned", scrolled(t, moved, back...))
		})
	}
}

// TestOverviewFocusMarkerSurvivesEveryWidth guards FR-002: the marker keeps the
// first cell in both character sets.
func TestOverviewFocusMarkerSurvivesEveryWidth(t *testing.T) {
	for _, set := range []struct {
		charset charset
		marker  string
	}{{charsetUTF8, "▸"}, {charsetASCII, ">"}} {
		for _, width := range []int{1, 2, narrowWidth} {
			t.Run(fmt.Sprintf("%s at %d", set.charset, width), func(t *testing.T) {
				model := populatedModel(t)
				model.charset = set.charset
				model, _ = apply(t, model, tea.WindowSizeMsg{Width: width, Height: narrowHeight})
				assertFits(t, model.View().Content, width, narrowHeight)

				focused := focusedOverviewLine(t, model)
				if !strings.HasPrefix(focused, set.marker) {
					t.Fatalf("no line keeps the marker %q:\n%s", set.marker, model.View().Content)
				}
				if width < narrowWidth {
					return
				}
				if !strings.HasPrefix(focused, set.marker+" R1 ") {
					t.Errorf("focused row is %q, want the label behind a two-cell prefix", focused)
				}
				rows := bodyLines(t, model.View().Content)
				if !strings.HasPrefix(rows[1], "  R3 ") {
					t.Errorf("unfocused row is %q, want the label behind two blank cells", rows[1])
				}
			})
		}
	}
}

// TestOverviewFocusStaysVisibleWhenTheTerminalShrinks guards the containment a
// resize applies to a focus near the end of the previous window.
func TestOverviewFocusStaysVisibleWhenTheTerminalShrinks(t *testing.T) {
	model, _ := apply(t, scrollOverviewModel(t, scrollRepositories),
		tea.WindowSizeMsg{Width: wideWidth, Height: scrollTerminalHeight})
	model = scrolled(t, model, "down", "down", "down", "down", "down")

	model, _ = apply(t, model, tea.WindowSizeMsg{Width: wideWidth, Height: chromeLines + 3})

	if got := focusedOverviewRow(t, model); got != 6 {
		t.Errorf("focus is on repository %d after shrinking, want 6", got)
	}
}
