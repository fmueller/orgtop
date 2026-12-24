package tui

// viewport is the scrolling mechanism both root views share: the first rendered
// row plus the single clamp that keeps a window inside its content. Each view
// owns its own viewport, and the shell preserves it across mode switches so a
// view keeps its scroll position (FR-007).
type viewport struct {
	// offset is the first rendered row.
	offset int
}

// scrolled returns the viewport moved by one scrolling keystroke over count
// lines in a body of height rows. The offset is clamped before and after the
// move, so a refresh that shrank the content or a resize that grew the body
// never leaves the window past its last position.
func (v viewport) scrolled(keystroke string, count, height int) viewport {
	moved := viewport{offset: stepped(v.clamped(count, height), keystroke, height)}
	return viewport{offset: moved.clamped(count, height)}
}

// clamped bounds the stored first rendered row so the window always ends at the
// last line. A non-positive height renders unbounded, where nothing scrolls.
func (v viewport) clamped(count, height int) int {
	if height <= 0 {
		return 0
	}
	return min(max(v.offset, 0), max(count-height, 0))
}

// revealing returns the viewport moved only enough to show the line. Without
// body rows there is no window to align, so the offset is only retained.
func (v viewport) revealing(line, count, height int) viewport {
	if height == 0 {
		return viewport{offset: v.retained(count)}
	}
	offset := v.clamped(count, height)
	if height > 0 {
		offset = min(max(offset, line-height+1), line)
	}
	return viewport{offset: offset}
}

// stepped returns the focus or offset moved by one keystroke in a body of height
// rows. The caller bounds the result by its own rows.
func stepped(position int, keystroke string, height int) int {
	page := max(height, 1)
	switch keystroke {
	case "up":
		return position - 1
	case "down":
		return position + 1
	case "pgup":
		return position - page
	case "pgdown":
		return position + page
	}
	return position
}

// retained bounds an offset while a reported terminal size has no body rows.
// There is no visible window to align, so the last prepared row is the furthest
// valid position; restoring a positive height can then clamp that position to
// the new window without first losing it.
func (v viewport) retained(count int) int {
	return min(max(v.offset, 0), max(count-1, 0))
}
