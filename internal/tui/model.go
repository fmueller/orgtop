package tui

import (
	"context"
	"errors"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/fmueller/orgtop/internal/domain"
)

// chromeLines is the number of shared header and footer lines the body yields.
const chromeLines = 2

// ErrNoSource reports that the root model was constructed without a refresh
// source. The model cannot refresh without one, so New rejects it instead of
// building a model whose first refresh is guaranteed to fail.
var ErrNoSource = errors.New("no refresh source provided")

// Model is OrgTop's root Bubble Tea model. It owns the active mode, the
// terminal dimensions, the shared state every view reads, each view's own state
// slot, and the refresh and Rain lifecycles. Rendering only formats that state.
type Model struct {
	state    State
	mode     Mode
	width    int
	height   int
	sized    bool
	overview overview
	stream   stream
	rain     rain
	// interesting is the bounded RG-007 strip Rain renders beneath its field.
	// It is prepared beside the field rather than inside it, because it ages
	// against its own monotonic reference and never freezes with Rain pause.
	interesting interesting
	// charset is the glyph repertoire the shared category vocabulary is drawn
	// from, and capability how much colour the effective terminal profile
	// renders. Both are injected prepared state rather than a probe of the live
	// terminal, so an identical input always renders identically (RG-008).
	charset    charset
	capability colorCapability
	// ctx bounds every refresh. Bubble Tea drives the model by message, so the
	// cancelable root of the source work has to live with the model itself.
	ctx context.Context
	// cancel stops in-flight source work at shutdown.
	cancel context.CancelFunc
	// source performs one atomic refresh of the Scope.
	source Source
	// expander performs one bounded organization expansion. It stays nil for an
	// invocation without an organization selector, which never expands.
	expander Expander
	// enricher settles the changed-file evidence of a refresh's retained events.
	// It stays nil for a build without evidence coordination, which leaves path
	// membership undecided rather than deciding it without evidence.
	enricher Enricher
	// selection is the fixed selection every poll of one refresh reads. It is
	// valid only once hasSelection reports a successful expansion, or from
	// construction for an invocation without a selector.
	selection Selection
	// hasSelection reports whether a fixed selection exists to poll.
	hasSelection bool
	// nextExpansion is the instant the next expansion attempt becomes due.
	nextExpansion time.Time
	// now supplies the instant a success is recorded at.
	now func() time.Time
	// tick schedules the next attempt after a delay.
	tick func(time.Duration) tea.Cmd
	// rainTick schedules the next message of the one Rain timer chain.
	rainTick func(uint64, time.Duration) tea.Cmd
	// pending reports whether a refresh is in flight.
	pending bool
}

// Option replaces one optional seam of the root model after New has built its
// defaults. Every seam an Option reaches stays optional, so the binary's own
// wiring passes none of them and keeps the production defaults.
type Option func(*Model)

// WithClock replaces the clock the model stamps a recorded success with, so a
// test outside the package can pin the instant rendered ages are measured from
// (NFR-006). A nil now keeps the default, time.Now, following the shape
// github.Source.Now already uses.
func WithClock(now func() time.Time) Option {
	return func(model *Model) {
		if now != nil {
			model.now = now
		}
	}
}

// WithExpander binds the organization expansion the lifecycle runs before the
// polls of a due refresh. Without one the model never expands and polls the
// exact selection it was built with, which is the invocation without an
// organization selector. A nil expander keeps that default.
func WithExpander(expander Expander) Option {
	return func(model *Model) {
		if expander != nil {
			model.expander = expander
			model.selection, model.hasSelection = Selection{}, false
		}
	}
}

// WithEnricher binds the changed-file evidence coordination the lifecycle runs
// between a successful poll and aggregation. Without one the lifecycle polls
// and aggregates exactly as v0.1 does, and a path Scope it cannot decide stays
// unknown. A nil enricher keeps that default.
func WithEnricher(enricher Enricher) Option {
	return func(model *Model) {
		if enricher != nil {
			model.enricher = enricher
		}
	}
}

// New returns the root model for the selected scope in its initial loading
// state, with its first refresh already owned by Init. ctx bounds every refresh
// the model starts. Options replace optional seams; supplying none yields the
// production defaults.
//
// A missing source is rejected here, at the construction seam the caller still
// owns, and reported as ErrNoSource. Deferring it would surface the failure
// inside the refresh command Bubble Tea runs on its own goroutine, where the
// caller that built the model is no longer on the stack.
func New(ctx context.Context, scopes domain.ScopeSet, source Source, options ...Option) (Model, error) {
	if source == nil {
		return Model{}, ErrNoSource
	}
	refreshCtx, cancel := context.WithCancel(ctx)
	model := Model{
		state:        State{Scopes: scopes, Freshness: FreshnessLoading},
		ctx:          refreshCtx,
		cancel:       cancel,
		source:       source,
		selection:    exactSelection(scopes),
		hasSelection: true,
		rain:         newRain(),
		interesting:  newInteresting(),
		now:          time.Now,
		tick:         tickAfter,
		rainTick:     rainTickAfter,
		pending:      true,
	}
	for _, option := range options {
		option(&model)
	}
	return model, nil
}

// Init implements tea.Model. The first refresh runs as a command, so the
// initial LOADING render is never delayed by source I/O (FR-007). The single
// Rain timer chain starts beside it and then continues while any view is
// active, so Rain is never a view that only begins moving once it is selected
// (RG-006). The refresh is the first batched command, so a caller driving the
// refresh chain by hand can start it without also arming the Rain timer.
func (m Model) Init() tea.Cmd {
	return tea.Batch(m.refresh(), m.rainTick(m.rain.chain, rainStep))
}

// Update implements tea.Model.
func (m Model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height, m.sized = max(message.Width, 0), max(message.Height, 0), true
		m = m.resizedRain()
		m = m.clampedViews()
	case tea.KeyPressMsg:
		return m.handleKey(message)
	case refreshDueMsg:
		return m.startRefresh()
	case refreshedMsg:
		return m.applyRefresh(message)
	case rainTickMsg:
		return m.applyRainTick(message)
	}
	return m, nil
}

// handleKey applies navigation and quit keystrokes.
func (m Model) handleKey(message tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	keystroke := message.String()
	switch keystroke {
	case "q", "ctrl+c":
		m.cancel()
		return m, tea.Quit
	case "1":
		m = m.switched(ModeOverview)
	case "2":
		m = m.switched(ModeStream)
	case "3":
		m = m.switched(ModeRain)
	case "tab":
		m = m.switched(m.mode.toggled())
	case "up", "down", "pgup", "pgdown":
		m = m.scroll(keystroke)
	case "enter":
		m = m.opened()
	case "esc":
		m = m.back()
	default:
		m = m.handleRainKey(keystroke).handleStreamKey(keystroke)
	}
	return m, nil
}

// switched selects the view. Leaving Stream clears its filter here and nowhere
// else, so Stream lists every event whenever a view key opens it (v0.3.0 FR-004).
func (m Model) switched(mode Mode) Model {
	if mode != ModeStream && m.stream.filter.Active() {
		width, height := m.budget()
		m.stream = m.stream.filtered(domain.StreamFilter{}, m.state, width, contentHeight(height))
	}
	m.mode = mode
	return m
}

// handleRainKey applies the controls RG-006 gives Rain alone: `p` freezes and
// resumes the field, `-` and `+` step the recency window, and `[` and `]` move
// one fixed Scope page. It ignores them in another view, so a keystroke never acts
// on a field the operator is not looking at. Stream gives `p` its own meaning.
func (m Model) handleRainKey(keystroke string) Model {
	if m.mode != ModeRain {
		return m
	}
	switch keystroke {
	case "p":
		m.rain = m.rain.toggledPause()
	case "-":
		m.rain = m.rain.windowed(-1, m.state.Scopes, m.state.Scoped)
	case "+":
		m.rain = m.rain.windowed(1, m.state.Scopes, m.state.Scoped)
	case "[":
		m.rain = m.rain.paged(-1)
	case "]":
		m.rain = m.rain.paged(1)
	}
	return m
}

// handleStreamKey applies the condition keys v0.3.0 FR-005 gives Stream alone.
func (m Model) handleStreamKey(keystroke string) Model {
	if m.mode != ModeStream {
		return m
	}
	width, height := m.budget()
	m.stream = m.stream.narrowed(keystroke, m.state, width, contentHeight(height))
	return m
}

// resizedRain applies the new terminal size to the Rain field, measured over
// the content area the shared chrome leaves and staying unbounded while the
// terminal size is still unknown. Resize recomputes columns and reselects the
// fixed page holding the retained anchor; it never changes age, admission,
// pause state, queue order, or omission totals (RG-006).
//
// A reported size shorter than the shared chrome is a real bound of zero
// content rows, not the unbounded size of a terminal that has not reported
// yet, so the subtraction is floored rather than allowed to reach the negative
// sentinel. Otherwise the field would keep the rows the previous size granted
// and the disjoint hidden-item accounting would believe in rows the terminal
// cannot show.
func (m Model) resizedRain() Model {
	width, height := m.budget()
	height = contentHeight(height)
	// The field is sized over the rows RG-007's height collapse leaves it once
	// the strip has taken its share of the same body.
	rows, _ := m.interesting.rows(m.rain.stripBudget(m.charset, width, height))
	m.rain = m.rain.resized(width, m.rain.fieldRows(m.charset, width, height, rows))
	return m
}

// clampedViews applies the current body budgets to the retained Overview and
// Stream navigation state. Overview's focus stays on the Scope it follows.
// Otherwise it preserves numeric position where possible and prevents a repeated
// resize or refresh from leaving a blank trailing window.
func (m Model) clampedViews() Model {
	width, height := m.budget()
	bodyHeight := contentHeight(height)
	m.overview = m.overview.reconciled(m.state, bodyHeight)
	// The open detail follows its stable source event ID before focus is
	// clamped, so the clamp reconciles the index the detail moved to rather
	// than the one the previous snapshot left behind.
	m.stream = m.stream.followedDetail(m.state, width, bodyHeight)
	_, lines, rowHeight := m.stream.content(m.state, width, bodyHeight)
	m.stream = m.stream.contained(len(lines), rowHeight)
	return m
}

// opened applies `enter` to the focused row. In Overview it opens Stream with
// only the focused Scope's events, newest first and without a detail left open
// there. In Stream it opens RG-012's bounded event detail. Rain has no focused
// row, so `enter` there opens nothing.
func (m Model) opened() Model {
	switch m.mode {
	case ModeOverview:
		followed, scope, focused := m.overview.opened(m.state)
		if !focused {
			return m
		}
		m.overview = followed
		m.stream = stream{filter: domain.StreamFilter{Scope: scope}}
		m.mode = ModeStream
	case ModeStream:
		m.stream = m.stream.openedDetail(m.state)
	}
	return m
}

// back undoes one step in Stream: it closes an open detail, which returns to the
// unchanged focused event and viewport, then clears the conditions besides the
// Scope together, and then leaves a Scope condition for Overview. Only Stream has
// such steps, so `esc` does nothing in another view: a keystroke never acts on a
// view the operator is not looking at, the same rule Rain's own controls follow.
// Switching away and back therefore returns to the detail the operator left.
func (m Model) back() Model {
	switch {
	case m.mode != ModeStream:
		return m
	case m.stream.detail.open:
		m.stream = m.stream.closedDetail()
	case m.stream.filter.Narrowed():
		width, height := m.budget()
		m.stream = m.stream.filtered(domain.StreamFilter{Scope: m.stream.filter.Scope}, m.state, width, contentHeight(height))
	case m.stream.filter.Active():
		m = m.switched(ModeOverview)
	}
	return m
}

// scroll delegates a movement keystroke to the active view within the content
// area the shared chrome leaves. Rain has no rows to move through, so the
// keystroke does not reach a view behind it.
func (m Model) scroll(keystroke string) Model {
	width, height := m.budget()
	bodyHeight := contentHeight(height)
	switch m.mode {
	case ModeOverview:
		m.overview = m.overview.scrolled(keystroke, m.state, bodyHeight)
	case ModeStream:
		m.stream = m.stream.scrolled(keystroke, m.state, width, bodyHeight)
	}
	return m
}

// View implements tea.Model. OrgTop owns the whole terminal while it runs, so
// the shell renders on the alternate screen and leaves the caller's screen
// untouched on exit (FR-001).
func (m Model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	return view
}

// render composes the shared chrome around the active view's body. The header
// wins the tightest budgets, then the quit hint, then the body.
func (m Model) render() string {
	width, height := m.budget()
	if height == 0 {
		return ""
	}
	bodyHeight := contentHeight(height)
	header := renderHeader(m.state, m.mode, width, m.overflow(width, bodyHeight))
	if height == 1 {
		return header
	}
	footer := m.footer(width, bodyHeight)
	if height == chromeLines {
		return strings.Join([]string{header, footer}, "\n")
	}
	return strings.Join([]string{header, m.body(width, bodyHeight), footer}, "\n")
}

// contentHeight subtracts the shared chrome from a reported terminal height.
// The unbounded pre-resize sentinel remains negative; a reported height at or
// below the chrome is a real zero-row body.
func contentHeight(height int) int {
	if height < 0 {
		return unbounded
	}
	return max(height-chromeLines, 0)
}

// overflow returns the active view's header accounting. Scrolling views report
// hidden rows; Rain reports its prepared fixed page and disjoint hidden items.
func (m Model) overflow(width, height int) overflowRange {
	switch m.mode {
	case ModeOverview:
		aggregates := m.state.Scoped.Aggregates()
		if !hasObservations(aggregates) {
			return m.withSourceCoverage(quietOverviewRange(m.overview.offset, len(aggregates), height))
		}
		return m.withSourceCoverage(visibleRange("scopes", m.overview.offset, len(aggregates), height))
	case ModeStream:
		// Open detail scrolls its own wrapped lines, so the header accounts for
		// the lines it hides rather than for the events behind it.
		if lines, clipped, open := m.stream.detailContent(m.state, width); open {
			detail := visibleRange(detailRange, m.stream.detail.offset, len(lines), height)
			detail.clippedGraphemes = clipped
			return m.withSourceCoverage(detail)
		}
		_, lines, rowHeight := m.stream.content(m.state, width, height)
		if m.stream.stateLine(m.state.Freshness, len(m.stream.events(m.state))) != "" {
			return m.withSourceCoverage(overflowRange{})
		}
		return m.withSourceCoverage(visibleRange("events", m.stream.offset, len(lines), rowHeight))
	case ModeRain:
		field := m.rain.field()
		if field.scopes == 0 {
			return m.withSourceCoverage(overflowRange{})
		}
		return m.withSourceCoverage(overflowRange{
			kind:           "scopes",
			first:          field.first,
			last:           field.last,
			total:          field.scopes,
			hiddenItems:    field.hiddenItems,
			discloseHidden: true,
			singularScope:  true,
		})
	default:
		return m.withSourceCoverage(overflowRange{})
	}
}

// withSourceCoverage attaches the prepared global source accounting and Stream's
// filter state to the active view's own range. The range and source cut remain
// separate forms, so viewport hiding, Rain page omission, and source truncation
// cannot be merged.
func (m Model) withSourceCoverage(r overflowRange) overflowRange {
	r.sourceRetained = m.state.Scoped.RetainedEvents()
	r.sourceTotal = m.state.Scoped.TotalEvents()
	r.filtered = m.stream.filter.Active()
	return r
}

// quietOverviewRange accounts only for Scope rows while the separate empty
// state occupies the first body line. Its first/last values therefore remain
// Scope ordinals rather than including that explanatory line.
func quietOverviewRange(offset, total, height int) overflowRange {
	if total <= 0 || height < 0 || height >= total+1 {
		return overflowRange{}
	}
	if height <= 0 {
		return overflowRange{kind: "scopes", total: total}
	}
	offset = viewport{offset: offset}.clamped(total+1, height)
	first, last := max(offset, 1), min(offset+height-1, total)
	if last < first {
		return overflowRange{kind: "scopes", total: total}
	}
	if first == 1 && last == total {
		return overflowRange{}
	}
	return overflowRange{kind: "scopes", first: first, last: last, total: total}
}

// visibleRange builds a range only when the current viewport hides rows.
func visibleRange(kind string, offset, total, height int) overflowRange {
	if height < 0 || total <= height {
		return overflowRange{}
	}
	if height <= 0 {
		return overflowRange{kind: kind, total: total}
	}
	offset = viewport{offset: offset}.clamped(total, height)
	return overflowRange{kind: kind, first: offset + 1, last: min(offset+height, total), total: total}
}

// footer renders the shared control hints for the body the size leaves. A Rain
// body too short for a strip line of its own moves RG-007's strip accounting
// into the footer, where it replaces the optional hints and keeps the mandatory
// quit hint; every other view and size renders the shared footer unchanged.
func (m Model) footer(width, bodyHeight int) string {
	if m.mode != ModeRain {
		return renderFooter(m.mode, m.stream, width)
	}
	accounting, owed := m.interesting.footerAccounting(m.rain.stripBudget(m.charset, width, bodyHeight))
	if !owed {
		return renderFooter(m.mode, m.stream, width)
	}
	return renderStripFooter(accounting, width)
}

// budget returns the render budget. Both dimensions stay unbounded until a
// resize message reports the terminal size; a reported zero is a real bound.
func (m Model) budget() (width, height int) {
	if !m.sized {
		return unbounded, unbounded
	}
	return m.width, m.height
}

// body delegates rendering to the active view within the content area the
// shared chrome leaves.
func (m Model) body(width, height int) string {
	switch m.mode {
	case ModeStream:
		return m.stream.render(m.state, m.charset, width, height)
	case ModeRain:
		return m.rain.render(m.state, m.interesting, m.charset, m.capability, width, height)
	default:
		return m.overview.render(m.state, m.charset, width, height)
	}
}

// renderBody windows the view's lines at its clamped offset and fills the
// content area. A negative height leaves the content unbounded.
func renderBody(lines []string, view viewport, width, height int) string {
	visible := lines[view.clamped(len(lines), height):]
	if height > 0 && len(visible) > height {
		visible = visible[:height]
	}

	rendered := make([]string, max(len(visible), height))
	for index, line := range visible {
		rendered[index] = bodyStyle.Render(shorten(line, width))
	}
	return strings.Join(rendered, "\n")
}
