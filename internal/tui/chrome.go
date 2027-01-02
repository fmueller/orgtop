package tui

import (
	"fmt"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/fmueller/orgtop/internal/domain"
)

const (
	appName = "OrgTop"
	// transportLabel is constant: the Events API is near-current, never live.
	transportLabel = "POLLING"
	separator      = " · "
	clockLayout    = "15:04:05"
)

// unbounded is the width or height limit that constrains nothing. It marks a
// terminal size the shell has not been told yet, never a reported size of zero.
const unbounded = -1

// field is one styled header segment. Layout decisions use the plain text, so
// the measured width never depends on the emitted escape sequences.
type field struct {
	text  string
	style lipgloss.Style
}

// overflowRange is the active view's one-based inclusive visible range over
// its prepared rows. A zero first/last pair means the view has no body row at
// the current height, while total still accounts for what resize hid.
type overflowRange struct {
	kind               string
	first, last, total int
	sourceRetained     int
	sourceTotal        int
	hiddenItems        int
	discloseHidden     bool
	singularScope      bool
	// clippedGraphemes counts the detail graphemes a one-cell width replaced
	// with the placeholder. It is disjoint from every other counter here: it
	// accounts for horizontal substitution, never for a hidden row.
	clippedGraphemes int
	// filtered reports that a filter narrows the rows, which the view label marks.
	filtered bool
}

// filterMark follows the label of a view whose rows a filter narrows.
const filterMark = "*"

// forms returns RG-012's range ladder from full to minimum. The minimum counts
// everything outside the visible range, both above and below it. Rain adds its
// disjoint hidden Scope/item accounting to the same required segment: the
// minimum range already is the hidden-Scope count, so that rung does not repeat
// the count with a second label. Source truncation is a lower-priority segment
// and is attached by headerCandidates after stale evidence.
func (r overflowRange) forms() []string {
	if r.total <= 0 {
		// A detail that hides no line still discloses the graphemes its width
		// replaced, so the count survives a body tall enough for every line.
		return r.clippedForms()
	}
	if r.first == 0 || r.last == 0 {
		return r.withClipped([]string{
			fmt.Sprintf("%s 0 shown of %d", r.kind, r.total),
			fmt.Sprintf("0/%d", r.total),
			fmt.Sprintf("+%d", r.total),
		})
	}
	hidden := r.total - (r.last - r.first + 1)
	full := fmt.Sprintf("%s %d-%d of %d", r.kind, r.first, r.last, r.total)
	if r.singularScope && r.first == r.last {
		full = fmt.Sprintf("scope %d of %d", r.first, r.total)
	}
	compact := fmt.Sprintf("%d-%d/%d", r.first, r.last, r.total)
	if r.singularScope && r.first == r.last {
		compact = fmt.Sprintf("%d/%d", r.first, r.total)
	}
	forms := []string{
		full,
		compact,
		fmt.Sprintf("+%d", hidden),
	}
	if r.discloseHidden && hidden > 0 {
		forms[0] += fmt.Sprintf("%s+%d scopes hidden", separator, hidden)
		forms[1] += fmt.Sprintf("%s+%ds", separator, hidden)
	}
	if r.discloseHidden && r.hiddenItems > 0 {
		forms[0] += fmt.Sprintf("%s+%d items hidden", separator, r.hiddenItems)
		forms[1] += fmt.Sprintf("%s+%di", separator, r.hiddenItems)
		forms[2] += fmt.Sprintf("%s+%di", separator, r.hiddenItems)
	}
	return r.withClipped(forms)
}

// sourceForms describes the global source candidates before and after the
// newest-event retention bound. A missing total is intentionally silent: the
// renderer never invents a pre-truncation count for a snapshot built without
// that metadata.
func (r overflowRange) sourceForms() []string {
	if r.sourceRetained <= 0 || r.sourceTotal <= r.sourceRetained {
		return nil
	}
	discarded := r.sourceTotal - r.sourceRetained
	return []string{
		fmt.Sprintf("newest %d of %d", r.sourceRetained, r.sourceTotal),
		fmt.Sprintf("src %d/%d", r.sourceRetained, r.sourceTotal),
		fmt.Sprintf("+%d source", discarded),
	}
}

// withClipped appends the clipped-grapheme count to every rung of a prepared
// ladder, so no height leaves the substitution the width made undisclosed. The
// rungs below the full one carry the shortened spelling, exactly as the other
// disjoint counts on this ladder do.
func (r overflowRange) withClipped(forms []string) []string {
	clipped := r.clippedForms()
	if clipped == nil {
		return forms
	}
	full, short := clipped[0], clipped[1]
	forms[0] += separator + full
	for index := 1; index < len(forms); index++ {
		forms[index] += separator + short
	}
	return forms
}

// clippedForms returns the clipped-grapheme count in its full and shortened
// spellings, or nil when the width replaced nothing and there is no count to
// report (A-077).
func (r overflowRange) clippedForms() []string {
	if r.clippedGraphemes <= 0 {
		return nil
	}
	return []string{
		fmt.Sprintf("+%d clipped detail graphemes", r.clippedGraphemes),
		fmt.Sprintf("+%dg", r.clippedGraphemes),
	}
}

// renderHeader renders the widest header that fits the width. The active view,
// the transport label, and the freshness marker are always retained; scope
// context, the last success, and the product name give way to them.
func renderHeader(state State, mode Mode, width int, overflow ...overflowRange) string {
	candidates := headerCandidates(state, mode, overflow...)
	for _, candidate := range candidates {
		if fits(lipgloss.Width(plainFields(candidate)), width) {
			return joinFields(candidate)
		}
	}
	return truncate(plainFields(candidates[len(candidates)-1]), width)
}

// headerCandidates returns the header layouts from richest to sparsest.
func headerCandidates(state State, mode Mode, overflow ...overflowRange) [][]field {
	title := []field{{text: appName, style: titleStyle}}
	label := mode.Label()
	if len(overflow) > 0 && overflow[0].filtered {
		label += filterMark
	}
	core := []field{{text: label, style: viewStyle}, {text: transportLabel, style: transportStyle}}
	if marker := state.Freshness.Marker(); marker != "" {
		core = append(core, field{text: marker, style: markerStyle(state.Freshness)})
	}

	var cause []field
	if state.Cause != "" {
		cause = append(cause, field{text: state.Cause, style: causeStyle})
	}
	if state.SelectionCause != "" {
		cause = append(cause, field{text: state.SelectionCause, style: causeStyle})
	}
	var listed []field
	if state.Scopes.Len() > 0 {
		listed = []field{{text: scopeList(state.Scopes), style: contextStyle}}
	}
	counted := make([][]field, 0, 3)
	for _, form := range scopeContextForms(state.Scopes) {
		counted = append(counted, []field{{text: form, style: contextStyle}})
	}
	var updated []field
	if !state.LastSuccess.IsZero() {
		updated = []field{{text: "updated " + state.LastSuccess.Format(clockLayout), style: contextStyle}}
	}

	// context is the last context field a tightening header keeps. A stale
	// header must report the last-success time beside its cause (FR-008), so
	// there the scope summary gives way first; every other state keeps the
	// scope context the operator selected (FR-002), shortening it along its own
	// ladder before the field is dropped.
	context := counted
	if state.Freshness == FreshnessStale {
		context = [][]field{updated}
	}
	if len(context) == 0 {
		// A State without a context field still needs the rungs that carry
		// none, so the ladder keeps a single empty rung to render them.
		context = [][]field{nil}
	}

	forms := []string{""}
	sourceForms := []string{""}
	if len(overflow) > 0 {
		if prepared := overflow[0].forms(); len(prepared) > 0 {
			forms = prepared
		}
		if prepared := overflow[0].sourceForms(); len(prepared) > 0 {
			sourceForms = append(slices.Clone(prepared), "")
		}
	}
	// The badge ladder is the outermost dimension, so every other field gives
	// way before a secondary condition is collapsed into its status count.
	badged := badgeForms(secondaryBadges(state))
	perForm := 2 + len(counted) + 3*len(context)
	layouts := make([][]field, 0, len(badged)*len(forms)*perForm)
	// appendLayout keeps source coverage below every higher-priority field. A
	// layout that already dropped one of those fields cannot render source
	// coverage without making the omission look like complete evidence.
	appendLayout := func(sourceAllowed bool, prefix ...[]field) {
		head := slices.Concat(prefix...)
		if !sourceAllowed {
			layouts = append(layouts, head)
			return
		}
		for _, source := range sourceForms {
			candidate := slices.Clone(head)
			if source != "" {
				candidate = append(candidate, field{text: source, style: contextStyle})
			}
			layouts = append(layouts, candidate)
		}
	}
	// rungs appends the prefix once per rung of the surviving context ladder,
	// so the header shortens its context field before dropping it.
	rungs := func(sourceAllowed bool, prefix ...[]field) {
		head := slices.Concat(prefix...)
		for _, summary := range context {
			appendLayout(sourceAllowed, head, summary)
		}
	}
	for _, badges := range badged {
		primary := slices.Concat(core, badges)
		for _, form := range forms {
			required := slices.Clone(primary)
			if form != "" {
				required = append(required, field{text: form, style: contextStyle})
			}
			appendLayout(true, title, required, cause, listed, updated)
			for _, summary := range counted {
				appendLayout(true, title, required, cause, summary, updated)
			}
			rungs(true, title, required, cause)
			rungs(true, required, cause)
			rungs(len(cause) == 0, required)
			appendLayout(len(cause) == 0 && len(context) == 1 && len(context[0]) == 0, required)
		}
	}
	return withSelection(layouts, selectionForms(state.Selection))
}

// withSelection appends the RG-010 selection detail to every layout. The detail
// is the lowest-priority segment, so each layout first yields the detail from
// its full form down to nothing before the next layout drops a field the
// selection detail must never displace.
func withSelection(layouts [][]field, forms []string) [][]field {
	if len(forms) == 0 {
		return layouts
	}

	candidates := make([][]field, 0, len(layouts)*(len(forms)+1))
	for _, layout := range layouts {
		for _, form := range forms {
			candidates = append(candidates, append(slices.Clone(layout), field{text: form, style: contextStyle}))
		}
		candidates = append(candidates, layout)
	}
	return candidates
}

// selectionForms returns the RG-010 selection detail from its full summary down
// to its minimum, or nothing for an invocation without an organization
// selector. A bounded result is never presented as the complete organization:
// the omission count and the remaining-page condition survive into the forms
// that can still hold them.
func selectionForms(selection Selection) []string {
	if len(selection.Selectors) == 0 {
		return nil
	}

	omitted := 0
	for _, selector := range selection.Selectors {
		omitted += selector.Omitted
	}
	more := selection.PaginationRemains

	full := fmt.Sprintf("selection: %d repos · %d scopes · %d exact · %d expanded",
		selection.DistinctRepositories, selection.TotalScopes, selection.ExactScopes, selection.ExpandedScopes)
	compact := fmt.Sprintf("sel %d repos · %d scopes", selection.DistinctRepositories, selection.TotalScopes)
	if omitted > 0 {
		full += fmt.Sprintf("%s%d eligible omitted", separator, omitted)
		compact += fmt.Sprintf("%s%d omitted", separator, omitted)
	}
	if more {
		full += separator + "more eligible may be omitted"
		compact += separator + "more?"
	}

	forms := []string{full, compact}
	if minimum := selectionMinimum(omitted, more); minimum != "" {
		forms = append(forms, minimum)
	}
	return forms
}

// selectionMinimum returns the smallest form of the selection detail: the exact
// eligible-omission count, marked with the unknown remainder when more eligible
// repositories may exist. A selection that omitted nothing and left no page
// unconsumed has nothing left to disclose at this size.
func selectionMinimum(omitted int, more bool) string {
	switch {
	case omitted > 0 && more:
		return fmt.Sprintf("SEL %d+?", omitted)
	case omitted > 0:
		return fmt.Sprintf("SEL %d", omitted)
	case more:
		return "SEL ?"
	default:
		return ""
	}
}

// renderFooter renders the widest control hint that fits the width. The quit
// hint is retained at every size, and the active view decides which controls
// are advertised, because Rain's own keys act in Rain alone.
func renderFooter(mode Mode, stream stream, width int) string {
	candidates := footerCandidates(mode, stream)
	for _, candidate := range candidates {
		if fits(lipgloss.Width(candidate), width) {
			return footerStyle.Render(candidate)
		}
	}
	return footerStyle.Render(truncate(candidates[len(candidates)-1], width))
}

// footerCandidates advertises only the controls the active view implements.
// Stream's open detail is its own control surface: it scrolls its wrapped lines
// and returns with `esc`, and it opens nothing further. A filtered list also
// advertises `esc`.
func footerCandidates(mode Mode, stream stream) []string {
	switch {
	case mode == ModeRain:
		return rainFooterCandidates
	case mode == ModeStream && stream.detail.open:
		return detailFooterCandidates
	case mode == ModeStream && stream.filter.Active():
		return filteredFooterCandidates
	case mode == ModeStream:
		return streamFooterCandidates
	}
	return overviewFooterCandidates
}

// The shared navigation hint every footer leads with, in its full and its
// compact spelling.
var (
	fullNavigation    = []string{"1 overview", "2 stream", "3 rain", "tab switch"}
	compactNavigation = []string{"1/2/3/tab switch"}
)

// overviewFooterCandidates advertises Overview's own controls: arrows move its
// focused Scope row, page keys move that focus by a page, and `enter` opens the
// Scope's events. That action outlasts every other optional hint.
var overviewFooterCandidates = []string{
	hintLine(fullNavigation, []string{"up/down focus", "pgup/pgdn page", "enter events"}),
	hintLine(compactNavigation, []string{"up/down focus", "pgup/pgdn page", "enter events"}),
	hintLine(compactNavigation, []string{"up/down focus", "enter events"}),
	hintLine(compactNavigation, []string{"enter events"}),
	hintLine(nil, []string{"enter events"}),
	quitHint,
}

// streamFooterCandidates advertises Stream's own controls: arrows move its
// focused event, page keys move that focus by a page, `enter` opens bounded
// detail over the focused event, and `c`, `a`, and `p` narrow the list.
var streamFooterCandidates = streamFooterLadder()

// filteredFooterCandidates adds the `esc` that clears the narrowing conditions or
// leaves a Scope condition for Overview.
var filteredFooterCandidates = streamFooterLadder("esc back")

// streamFooterLadder builds the Stream list's hints with the optional way back.
// The passive hints give way before the condition keys (v0.3.0 FR-006).
func streamFooterLadder(back ...string) []string {
	controls := slices.Concat([]string{"up/down focus", "pgup/pgdn page", "enter detail", "c category", "a actor", "p PR"}, back)
	return []string{
		hintLine(fullNavigation, controls),
		hintLine(compactNavigation, controls),
		hintLine(compactNavigation, slices.Concat([]string{"enter detail", "c/a/p narrow"}, back)),
		hintLine(nil, []string{"enter detail"}),
		quitHint,
	}
}

// detailFooterCandidates advertises the open detail's own controls: it scrolls
// its wrapped lines and `esc` returns to the focused event it was opened from.
var detailFooterCandidates = contextualFooterLadder(
	"esc back",
	[]string{"up/down scroll", "pgup/pgdn page", "esc back"},
	[]string{"up/down scroll", "esc back"},
)

// rainFooterCandidates advertises Rain's own controls: it neither scrolls nor
// pages by row, so it advertises its fixed Scope pages, its recency window, and
// its pause instead.
var rainFooterCandidates = footerLadder(
	[]string{"[/] page", "-/+ window", "p pause"},
	[]string{"[/] page", "p pause"},
)

// quitHint is the one control every footer retains at every size (FR-011).
const quitHint = "q quit"

// renderStripFooter renders the collapsed Rain footer: RG-007's strip
// accounting in place of the optional hints, ahead of the mandatory quit hint.
// The compact rung spends its separator on the counts, because that is what
// lets the worst-case accounting and the quit hint share twenty cells: the
// collapsed strip shows none, hides at most the 20 it stores, and omits at most
// the 480 the retained 500 leave, so `I15m:0/20/480 q quit` fits exactly. Below
// that the explicit `I15+` overflow indicator marks the entries the size is
// holding back, which `2` reaches in Stream.
func renderStripFooter(accounting stripAccounting, width int) string {
	overflow := quitHint
	if accounting.overflowing() {
		overflow = stripOverflowHint
	}
	candidates := []string{
		accounting.spell(stripCountForms[0]) + separator + quitHint,
		accounting.spell(stripCountForms[1]) + separator + quitHint,
		accounting.spell(stripCountForms[2]) + " " + quitHint,
		overflow,
		quitHint,
	}
	for _, candidate := range candidates {
		if fits(lipgloss.Width(candidate), width) {
			return footerStyle.Render(candidate)
		}
	}
	return footerStyle.Render(truncate(quitHint, width))
}

// footerLadder builds one view's hints from richest to sparsest: the full
// navigation with the view's own controls, then the compact navigation with
// those controls and with the shorter set, then navigation alone, and finally
// the quit hint every size retains.
func footerLadder(controls, shorter []string) []string {
	return []string{
		hintLine(fullNavigation, controls),
		hintLine(compactNavigation, controls),
		hintLine(compactNavigation, shorter),
		hintLine(compactNavigation, nil),
		quitHint,
	}
}

// contextualFooterLadder inserts the active Stream action ahead of redundant
// navigation and passive scrolling hints. At constrained widths, the action
// remains paired with the mandatory quit hint instead of disappearing with
// the rest of the control surface (FR-011, RG-012).
func contextualFooterLadder(contextual string, controls, shorter []string) []string {
	return slices.Insert(footerLadder(controls, shorter), 2, hintLine(nil, []string{contextual}))
}

// hintLine joins one navigation spelling, the advertised controls, and the quit
// hint that closes every footer.
func hintLine(navigation, controls []string) string {
	return strings.Join(slices.Concat(navigation, controls, []string{quitHint}), separator)
}

// scopeList names every selected repository in request order.
func scopeList(scopes domain.ScopeSet) string {
	names := make([]string, 0, scopes.Len())
	for _, repository := range scopes.Repositories() {
		names = append(names, repository.String())
	}
	return strings.Join(names, ", ")
}

// scopeContextForms summarizes the selection when the full list does not fit
// (FR-002), as RG-012's ladder from `<R> repos · <S> scopes` to `<S> scopes`
// and then `<S>S`. The repository count and the Scope count are separate,
// because a mixed selection holds more Scopes than repositories and a Scope
// count is never a repository count.
func scopeContextForms(scopes domain.ScopeSet) []string {
	if scopes.Len() == 0 {
		return nil
	}
	repositories := len(scopes.Repositories())
	total := scopes.Len()
	return []string{
		fmt.Sprintf("%d repos%s%d scopes", repositories, separator, total),
		fmt.Sprintf("%d scopes", total),
		fmt.Sprintf("%dS", total),
	}
}

// joinFields renders the fields with their semantic styles.
func joinFields(fields []field) string {
	rendered := make([]string, 0, len(fields))
	for _, current := range fields {
		rendered = append(rendered, current.style.Render(current.text))
	}
	return strings.Join(rendered, separator)
}

// plainFields joins the field texts without styling them.
func plainFields(fields []field) string {
	texts := make([]string, 0, len(fields))
	for _, current := range fields {
		texts = append(texts, current.text)
	}
	return strings.Join(texts, separator)
}

// shortenedMark marks content the width could not hold, so a cut line is not
// read as the whole line (FR-010).
const shortenedMark = "…"

// fits reports whether a width satisfies the limit.
func fits(width, limit int) bool { return limit < 0 || width <= limit }

// shorten cuts the text to the limit and marks it as shortened. The mark is
// paid for out of the same limit, so a marked line is never wider than the
// unmarked one it replaces, and a limit too tight to hold the mark yields
// nothing rather than an unmarked cut.
//
// The bodies both views render go through here; the header and the footer do
// not. Each of those already has an explicit ladder that drops whole fields to
// fit, so their shortening is announced by what is missing rather than by a
// mark, and their final cut happens at widths where the mark would consume the
// last readable cells.
func shorten(text string, limit int) string {
	if fits(lipgloss.Width(text), limit) {
		return text
	}
	markWidth := lipgloss.Width(shortenedMark)
	if limit < markWidth {
		return ""
	}
	return truncate(text, limit-markWidth) + shortenedMark
}

// truncate cuts the text to the limit without marking it. The cut lands on a
// whole grapheme cluster, so a combining sequence is kept or dropped entire
// rather than split, and a cluster whose cells the limit cannot hold is dropped
// rather than emitted as the narrower code point it starts with.
func truncate(text string, limit int) string {
	if fits(lipgloss.Width(text), limit) {
		return text
	}
	return ansi.Truncate(text, limit, "")
}
