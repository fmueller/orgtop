package tui

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"charm.land/lipgloss/v2"

	"github.com/fmueller/orgtop/internal/domain"
)

// minDetailWidth is how much of the actor and description a row must still be
// able to show for its layout to count as fitting. Descriptions are free-form,
// so measuring a layout against the longest one would drop every terminal to
// the sparsest spelling; the shared body truncates whatever still overflows.
const minDetailWidth = 20

// streamGaps is the number of column gaps one full row holds: between the age,
// repository, category, and Scope context columns, and before the detail.
const streamGaps = 4

// streamChrome is the number of content-area lines Stream reserves for its own
// chrome: the coverage disclosure and the column headings. FR-007 lets a view
// reserve further fixed lines of its own beyond the shared header and footer;
// these are Stream's.
const streamChrome = 2

// streamFocusBlank reserves the two cells every Stream and Overview row uses for
// focus feedback. Keeping the prefix on unfocused rows preserves the column
// alignment while the marker moves with focus.
const streamFocusBlank = "  "

// boundedDisclosure is what Stream adds to its event count when the FR-006 bound
// discarded older events, so a list that ends at the bound says so rather than
// ending without explanation (FR-010).
const boundedDisclosure = "older activity was discarded at this limit"

// eventCount labels the number of events one snapshot holds.
var eventCount = countLabel{singular: "event", plural: "events"}

// stream is the Stream view's state slot and rendering seam. It renders the
// snapshot's events in their deterministic reverse-chronological order and
// windows them manually, so no component library is needed (FR-010).
type stream struct {
	// viewport is the Stream's own scroll position, moved and clamped by the
	// mechanism both views share.
	viewport
	// focus is the prepared event keyboard navigation addresses. It is retained
	// independently from the first visible row so movement within a window does
	// not needlessly scroll it.
	focus int
	// filter narrows the listed events. It is active only while Stream is the
	// active view, because leaving Stream clears it.
	filter domain.StreamFilter
	// detail is the bounded event detail `enter` opens over the focused event.
	// It is Stream's own state, so the focused event and the row viewport it
	// returns to are untouched while it is open.
	detail streamDetail
}

// events returns the prepared events Stream lists under its filter.
func (s stream) events(state State) []domain.ScopedEvent {
	return s.filter.Apply(state.Scoped.StreamEvents())
}

// filtered returns the view under another filter. Focus stays on its event when
// that event still matches and moves to the newest match otherwise.
func (s stream) filtered(filter domain.StreamFilter, state State, width, height int) stream {
	before := s.events(state)
	s.filter = filter
	if s.focus < len(before) {
		s.focus, _ = eventIndex(s.events(state), before[s.focus].Event.ID)
	}
	_, lines, rowHeight := s.content(state, width, height)
	return s.contained(len(lines), rowHeight)
}

// narrowed applies one condition key. `c` steps the category, and `a` and `p` take
// the actor or pull request of the focused event, or clear that condition when it
// is active. The keys act only on the list, so they do nothing over an open detail
// and in the loading and error states (v0.3.0 FR-005).
func (s stream) narrowed(keystroke string, state State, width, height int) stream {
	if s.detail.open || state.Freshness == FreshnessLoading || state.Freshness == FreshnessError {
		return s
	}
	var focused domain.Event
	if events := s.events(state); s.focus < len(events) {
		focused = events[s.focus].Event
	}
	filter := s.filter
	switch keystroke {
	case "c":
		filter.Category = nextCategory(filter.Category)
	case "a":
		filter.Actor = toggledCondition(filter.Actor, focused.Actor)
	case "p":
		filter.PullRequest = toggledCondition(filter.PullRequest, focused.PullRequest())
	default:
		return s
	}
	return s.filtered(filter, state, width, height)
}

// toggledCondition clears an active condition and otherwise takes the focused
// event's value, whose zero value leaves the condition inactive.
func toggledCondition[C comparable](active, focused C) C {
	var none C
	if active != none {
		return none
	}
	return focused
}

// nextCategory returns the category after the given one in the published order.
// No category comes before the first and after the last.
func nextCategory(category domain.Category) domain.Category {
	next := slices.Index(categoryOrder, category) + 1
	if next == len(categoryOrder) {
		return ""
	}
	return categoryOrder[next]
}

// render returns the Stream body for the shared content area: the sticky chrome
// lines the view reserves, above the windowed event rows. Open detail replaces
// both, because it is a bounded reading of one event rather than a pane beside
// the list it was opened from.
func (s stream) render(state State, set charset, width, height int) string {
	if lines, _, open := s.detailContent(state, width); open {
		return renderBody(lines, s.detail.viewport, width, height)
	}
	focus := -1
	if s.stateLine(state.Freshness, len(s.events(state))) == "" {
		focus = s.focus
	}
	chrome, lines, rowHeight := s.contentFor(state, width, height, focus, set)
	rendered := make([]string, 0, len(chrome)+1)
	for _, line := range chrome {
		rendered = append(rendered, bodyStyle.Render(shorten(line, width)))
	}
	rendered = append(rendered, renderStreamBody(lines, s.viewport, width, rowHeight, focus, set))
	return strings.Join(rendered, "\n")
}

// scrolled returns the view moved by one scrolling keystroke over the rows that
// remain once Stream's own chrome has taken its lines.
func (s stream) scrolled(keystroke string, state State, width, height int) stream {
	if lines, _, open := s.detailContent(state, width); open {
		// Detail has no focused line, so its offset moves directly by one row
		// or by the detail rows the body holds, and clamps against them alone.
		s.detail.viewport = s.detail.scrolled(keystroke, len(lines), height)
		return s
	}
	_, lines, rowHeight := s.content(state, width, height)
	s = s.contained(len(lines), rowHeight)
	s.focus = stepped(s.focus, keystroke, rowHeight)
	return s.contained(len(lines), rowHeight)
}

// contained clamps focus and then moves the viewport only enough to reveal it.
func (s stream) contained(count, height int) stream {
	if count <= 0 {
		s.focus, s.offset = 0, 0
		return s
	}
	s.focus = min(max(s.focus, 0), count-1)
	s.viewport = s.revealing(s.focus, count, height)
	return s
}

// content returns Stream's sticky chrome lines, the scrollable lines beneath
// them, and the height those lines are windowed and clamped against.
// Rendering and scrolling both go through it, so the clamp and the render cannot
// disagree about how many rows the content area holds.
//
// The chrome describes rows, so the explicit states are given none, and it is
// subordinate to content: a content area that cannot hold all of it keeps one
// event row, dropping the coverage disclosure before the column headings that
// name what the remaining row means (FR-010, A-010). A filter reverses that
// order and keeps its coverage line above the no-match state, so a body of two
// rows still says why events are missing (v0.3.0 FR-006).
func (s stream) content(state State, width, height int) (chrome []string, lines []string, rowHeight int) {
	return s.contentFor(state, width, height, -1, charsetASCII)
}

// contentFor returns Stream's content with the focused row marked when a
// render has a focus index. Scrolling and clamp calculations pass -1 because
// they need only the prepared row count; keeping that path independent prevents
// visual feedback from changing navigation semantics.
func (s stream) contentFor(state State, width, height, focus int, set charset) (chrome []string, lines []string, rowHeight int) {
	events := s.events(state)
	if line := s.stateLine(state.Freshness, len(events)); line != "" {
		if line == noMatchingEvents && (height < 0 || height > 1) {
			return []string{s.coverage(state, 0, width)}, []string{line}, height - 1
		}
		return nil, []string{line}, height
	}

	laid := layoutFittingWidth(events, state.Scopes.Tokens(), state.LastSuccess, width)
	if height == 0 {
		return nil, renderStreamRows(laid.rows, focus, set), 0
	}
	chrome = []string{s.coverage(state, len(events), width), laid.heading.String()}
	// A non-positive height is unbounded and holds all of it; a bounded one
	// gives up chrome lines to keep one event row.
	for height > 0 && len(chrome) >= height {
		if s.filter.Active() {
			chrome = chrome[:len(chrome)-1]
		} else {
			chrome = chrome[1:]
		}
	}
	return chrome, renderStreamRows(laid.rows, focus, set), height - len(chrome)
}

// coverage returns the disclosure above the count listed events. Under a filter
// it names every condition and the count unfiltered Stream lists. A line too
// wide for the view shortens the Scope label first (v0.3.0 FR-006).
func (s stream) coverage(state State, count, width int) string {
	retained, total := state.Scoped.RetainedEvents(), state.Scoped.TotalEvents()
	if !s.filter.Active() {
		return streamCoverage(count, retained, total, state.Scoped.Truncated())
	}
	line := []string{fmt.Sprintf("%d of %s", count, eventCount.of(len(state.Scoped.StreamEvents())))}
	rest := narrowingTexts(s.filter)
	if total > retained {
		rest = append(rest, newestOf(retained, total))
	}
	if s.filter.HasScope() {
		budget := unbounded
		if width >= 0 {
			others := strings.Join(slices.Concat(line, []string{""}, rest), separator)
			budget = max(width-lipgloss.Width(others), 0)
		}
		line = append(line, filterScopeLabel(s.filter.Scope, state.Scopes.Tokens(), budget))
	}
	return strings.Join(append(line, rest...), separator)
}

// droppedLabelWidth is the fewest cells a label without a token shortens to. It is
// the narrowest column Rain gives a Scope when a page holds several.
const droppedLabelWidth = 12

// filterScopeLabel names the filter's Scope inside a budget of cells. The label
// shrinks no further than its token. A Scope the current selection dropped has no
// token, so its label keeps droppedLabelWidth cells and the line still names it.
func filterScopeLabel(scope domain.Scope, tokens map[domain.ScopeIdentity]string, budget int) string {
	if budget >= 0 {
		minimum := droppedLabelWidth
		if token, selected := tokens[scope.Identity()]; selected {
			minimum = lipgloss.Width(token)
		}
		budget = max(budget, minimum)
	}
	return shortenScopeLabel(scope, tokens, budget)
}

// narrowingTexts names the filter's conditions besides its Scope, in the order
// the coverage line lists them. Source text is escaped before it is measured.
func narrowingTexts(filter domain.StreamFilter) []string {
	var texts []string
	if filter.Category != "" {
		texts = append(texts, categoryText(filter.Category, registerRich))
	}
	if filter.Actor != "" {
		texts = append(texts, "by "+escapeControls(filter.Actor))
	}
	if (filter.PullRequest != domain.PullRequest{}) {
		texts = append(texts, escapeControls(filter.PullRequest.Repository.String()+" "+filter.PullRequest.Ref))
	}
	return texts
}

// newestOf states how many of the source's events the snapshot retained.
func newestOf(retained, total int) string {
	return fmt.Sprintf("newest %d of %d", retained, total)
}

// streamCoverage states how much activity the list represents. The visible row
// count is separate from the retained source count because Stream omits events
// that are only not-member for every selected Scope. The source wording names
// the per-repository fetch and global retention bounds without claiming either
// a full source page or complete history.
func streamCoverage(count, retained, total int, truncated bool) string {
	showing := "showing " + eventCount.of(count) + " (retained)"
	bounds := "newest 100 per repository" + separator + "newest 500 globally"
	if total > retained && retained > 0 {
		return showing + separator + boundedDisclosure + separator + newestOf(retained, total) + separator + bounds
	}
	if truncated {
		return showing + separator + boundedDisclosure
	}
	return showing
}

// noMatchingEvents is the explicit state of a filter that keeps no event. The
// snapshot itself may hold activity, so it never reads as noRecentActivity.
const noMatchingEvents = "No matching events in retained snapshot"

// stateLine returns the single explicit line Stream renders in place of its
// rows, or the empty string when it has events to lay out.
func (s stream) stateLine(freshness Freshness, events int) string {
	switch freshness {
	case FreshnessLoading:
		return "Loading recent events…"
	case FreshnessError:
		return "Recent events are unavailable"
	}
	switch {
	case events > 0:
		return ""
	case s.filter.Active():
		return noMatchingEvents
	}
	return noRecentActivity
}

// streamLayout labels one row layout: which shared register names the category,
// and how the heading row names the columns. The category is always text, so a
// monochrome terminal keeps the full encoding (FR-010). The age column has one
// spelling at every width, because it is already the narrowest honest one.
type streamLayout struct {
	// register selects the shared category text this layout has room for.
	register categoryRegister
	// headings names the columns in this layout's own register, so a sparser
	// row keeps sparser headings above it.
	headings streamHeadings
}

// streamHeadings names the four rendered columns of one layout.
type streamHeadings struct {
	age      string
	identity string
	category string
	scope    string
	detail   string
}

// name returns the layout's text encoding of the category. The spelling comes
// from the shared vocabulary, so a category the layout has never seen is spelled
// as the shared catch-all one rather than as an invention of this view (RG-008).
func (l streamLayout) name(category domain.Category) string {
	return categoryText(category, l.register)
}

// streamLayouts orders the row layouts from richest to sparsest.
var streamLayouts = []streamLayout{
	{
		register: registerRich,
		headings: streamHeadings{age: "age", identity: "repository", category: "category", scope: "scopes", detail: "actor" + separator + "description"},
	},
	{
		register: registerCompact,
		headings: streamHeadings{age: "age", identity: "repo", category: "type", scope: "scopes", detail: "detail"},
	},
}

// streamRow is one laid-out line: the focus prefix, aligned age, repository,
// and category, followed by the optional actor and description.
type streamRow struct {
	marker  string
	columns string
	detail  string
}

// String renders the row. A row without detail keeps no padding behind its
// category.
func (r streamRow) String() string {
	if r.detail == "" {
		return r.marker + strings.TrimRight(r.columns, " ")
	}
	return r.marker + r.columns + rowGap + r.detail
}

// required is the width the row needs to stay readable: its aligned columns and
// enough of the detail to start reading it.
func (r streamRow) required() int {
	prefix := lipgloss.Width(r.marker)
	if r.detail == "" {
		return prefix + lipgloss.Width(r.columns)
	}
	return prefix + lipgloss.Width(r.columns) + lipgloss.Width(rowGap) + min(lipgloss.Width(r.detail), minDetailWidth)
}

// laidOutStream is one layout applied to the snapshot: the column heading row
// and the event rows, sharing one set of column widths.
type laidOutStream struct {
	heading streamRow
	rows    []streamRow
}

// required returns the widest width the heading and the rows need.
func (l laidOutStream) required() int {
	widest := l.heading.required()
	for _, row := range l.rows {
		widest = max(widest, row.required())
	}
	return widest
}

// layoutFittingWidth returns the widest row layout that fits the width. Every
// snapshot event keeps a row; the shared body truncates what still overflows.
func layoutFittingWidth(events []domain.ScopedEvent, tokens map[domain.ScopeIdentity]string, lastSuccess time.Time, width int) laidOutStream {
	sparsest := len(streamLayouts) - 1
	for _, layout := range streamLayouts[:sparsest] {
		laid := layoutStream(events, tokens, lastSuccess, layout, width)
		if fits(laid.required(), width) {
			return laid
		}
	}
	return layoutStream(events, tokens, lastSuccess, streamLayouts[sparsest], width)
}

// renderStreamRows renders the laid-out rows as body lines, replacing the
// reserved blank prefix on the focused row with the selected character set's
// visible marker.
func renderStreamRows(rows []streamRow, focus int, set charset) []string {
	lines := make([]string, 0, len(rows))
	for index, row := range rows {
		if index == focus {
			row.marker = streamFocusPrefix(true, set)
		}
		lines = append(lines, row.String())
	}
	return lines
}

// streamFocusPrefix returns a visible focus marker in the launch's character
// set, or the fixed-width blank prefix reserved by every other row.
func streamFocusPrefix(focused bool, set charset) string {
	if !focused {
		return streamFocusBlank
	}
	if set == charsetUTF8 {
		return "▸ "
	}
	return "> "
}

// renderStreamBody windows and shortens Stream or Overview rows while preserving
// the focus marker at the smallest positive widths. The generic body renderer quite
// correctly announces a shortened line with `…`, but that would hide the one
// character that tells the operator which row an arrow key moved to.
func renderStreamBody(lines []string, view viewport, width, height, focus int, set charset) string {
	offset := view.clamped(len(lines), height)
	visible := lines[offset:]
	if height > 0 && len(visible) > height {
		visible = visible[:height]
	}

	rendered := make([]string, max(len(visible), height))
	for index, line := range visible {
		rowIndex := offset + index
		if rowIndex == focus {
			line = shortenFocusedStreamRow(line, width, set)
		} else {
			line = shorten(line, width)
		}
		rendered[index] = bodyStyle.Render(line)
	}
	return strings.Join(rendered, "\n")
}

// shortenFocusedStreamRow pays the same width budget as shorten while keeping
// the marker as the first visible cell. At one and two cells only the marker
// (and, when possible, its spacing) can be shown; wider rows retain the same
// marked truncation convention as every other body line.
func shortenFocusedStreamRow(line string, limit int, set charset) string {
	marker := streamFocusPrefix(true, set)
	rest := strings.TrimPrefix(line, marker)
	markerWidth := lipgloss.Width(marker)
	if limit < 0 {
		return line
	}
	if limit <= markerWidth {
		return truncate(marker, limit)
	}
	return marker + shorten(rest, limit-markerWidth)
}

// layoutStream lays out the heading row and one event per row in the snapshot's
// order, aligning the detail behind the widest repository identity and category
// name. The headings share those widths, so they stay above the values they
// name. Ages are right-aligned in their own column so the snapshot's
// reverse-chronological order reads straight down it (FR-010).
func layoutStream(events []domain.ScopedEvent, tokens map[domain.ScopeIdentity]string, lastSuccess time.Time, layout streamLayout, width int) laidOutStream {
	// The headings lead every column, so they are measured and laid out as the
	// first row and split back off once the widths are shared.
	ages := []string{layout.headings.age}
	identities := []string{layout.headings.identity}
	categories := []string{layout.headings.category}
	details := []string{layout.headings.detail}
	// The heading names the Scope column rather than holding a context of its
	// own, so only the event rows are prepared here and the column adds it.
	contexts := make([]scopeContext, 0, len(events))
	for _, scoped := range events {
		ages = append(ages, eventAge(scoped.Event.OccurredAt, lastSuccess))
		identities = append(identities, scoped.Event.Repository.String())
		categories = append(categories, layout.name(scoped.Event.Category))
		details = append(details, rowDetail(scoped.Event))
		contexts = append(contexts, newScopeContext(scoped.Memberships, tokens))
	}
	ageWidth, identityWidth, categoryWidth := widestWidth(ages), widestWidth(identities), widestWidth(categories)
	scopes := scopeColumn(contexts, layout.headings.scope, scopeBudget(width, ageWidth+identityWidth+categoryWidth))
	scopeWidth := widestWidth(scopes)

	laid := make([]streamRow, 0, len(ages))
	for index := range ages {
		columns := []string{
			padLeft(ages[index], ageWidth),
			padRight(identities[index], identityWidth),
			padRight(categories[index], categoryWidth),
		}
		if scopes != nil {
			columns = append(columns, padRight(scopes[index], scopeWidth))
		}
		laid = append(laid, streamRow{
			marker:  streamFocusBlank,
			columns: strings.Join(columns, rowGap),
			detail:  details[index],
		})
	}
	return laidOutStream{heading: laid[0], rows: laid[1:]}
}

// scopeBudget is how many cells the Scope context column may use: what the
// width has left once the focus prefix, aligned columns, and the gaps between
// all five of them have taken theirs. The free-form actor and description are
// the row's secondary detail and yield to Scope context rather than reserving
// cells ahead of it, so a constrained row loses description before it loses
// membership (FR-011). A non-positive width is unbounded and renders the
// complete context.
func scopeBudget(width, columns int) int {
	if width <= 0 {
		return unbounded
	}
	return max(0, width-lipgloss.Width(streamFocusBlank)-columns-streamGaps*lipgloss.Width(rowGap))
}

// scopeColumn renders the column heading and each row's Scope context within
// the budget, led by the heading like every other column so the rows stay
// aligned against it. A budget no row's context fits in yields no column at all,
// so a width that cannot carry Scope context spends nothing on an empty one; the
// prepared membership is unchanged and reappears when the width allows.
func scopeColumn(contexts []scopeContext, heading string, budget int) []string {
	rendered := make([]string, 0, len(contexts)+1)
	rendered = append(rendered, shorten(heading, budget))
	for _, context := range contexts {
		rendered = append(rendered, context.render(budget))
	}
	if widestWidth(rendered[1:]) == 0 {
		return nil
	}
	return rendered
}

// rowDetail joins the optional actor and description of one event, so an
// event without either keeps a row rather than an empty field. Escape source
// text before the row measures or shortens it, just as opened detail does.
func rowDetail(event domain.Event) string {
	present := make([]string, 0, 2)
	for _, field := range []string{event.Actor, event.Description} {
		if field != "" {
			present = append(present, escapeControls(field))
		}
	}
	return strings.Join(present, separator)
}

// openedDetail opens bounded detail over the focused prepared event. A Stream
// showing an explicit state line has no focused event to read, so `enter` there
// opens nothing rather than a detail with no facts behind it.
func (s stream) openedDetail(state State) stream {
	events := s.events(state)
	if s.stateLine(state.Freshness, len(events)) != "" || s.focus < 0 || s.focus >= len(events) {
		return s
	}
	s.detail = s.detail.opened(events[s.focus].Event.ID)
	return s
}

// closedDetail returns to the unchanged focused event and Stream viewport,
// neither of which detail ever moved.
func (s stream) closedDetail() stream {
	s.detail = streamDetail{}
	return s
}

// followedDetail moves the open detail with its stable source event ID through
// a refresh or a resize: a retained event moves Stream focus to its new index
// and clamps the detail's own offset against the republished lines, and a
// removed one closes detail and leaves the prior focus for the caller's clamp
// to reconcile.
//
// A body with no rows keeps the furthest valid line rather than the first, so
// restoring a positive height clamps a retained position instead of having
// already lost it.
func (s stream) followedDetail(state State, width, height int) stream {
	if !s.detail.open {
		return s
	}
	lines, _, open := s.detailContent(state, width)
	if !open {
		return s.closedDetail()
	}
	index, _ := eventIndex(s.events(state), s.detail.eventID)
	s.focus = index
	if height == 0 {
		s.detail.offset = s.detail.retained(len(lines))
	} else {
		s.detail.offset = s.detail.clamped(len(lines), height)
	}
	return s
}
