package domain

import "slices"

// StreamFilter is the combination of conditions that narrows Stream. An event
// must satisfy every active condition, and the zero filter has none.
type StreamFilter struct {
	// Scope keeps the events whose membership in it is member or unknown. The
	// zero Scope is no condition. The filter holds the Scope itself, so it can
	// still be named after a later selection dropped it.
	Scope Scope
}

// Active reports whether the filter has any condition.
func (f StreamFilter) Active() bool { return !f.Scope.Equal(Scope{}) }

// Apply returns the events that satisfy the filter, in their given order.
func (f StreamFilter) Apply(events []ScopedEvent) []ScopedEvent {
	if !f.Active() {
		return events
	}
	scope := f.Scope.Identity()
	matched := make([]ScopedEvent, 0, len(events))
	for _, event := range events {
		if slices.ContainsFunc(event.Memberships, func(membership ScopeMembership) bool {
			return membership.Scope.Identity() == scope && membership.Membership.Kind() != MembershipNotMember
		}) {
			matched = append(matched, event)
		}
	}
	return matched
}
