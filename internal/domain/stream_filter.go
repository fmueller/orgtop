package domain

import (
	"slices"
	"strings"
)

// StreamFilter is the combination of conditions that narrows Stream. An event
// must satisfy every active condition, and the zero filter has none.
type StreamFilter struct {
	// Scope keeps the events whose membership in it is member or unknown. The
	// zero Scope is no condition. The filter holds the Scope itself, so it can
	// still be named after a later selection dropped it.
	Scope Scope
	// Category keeps the events of one category. The empty one is no condition.
	Category Category
	// Actor keeps the events by one actor, compared without regard to letter
	// case. The empty one is no condition.
	Actor string
	// PullRequest keeps the events of one pull request. The zero one is no
	// condition.
	PullRequest PullRequest
}

// Active reports whether the filter has any condition.
func (f StreamFilter) Active() bool { return f.HasScope() || f.Narrowed() }

// HasScope reports whether the filter has a Scope condition.
func (f StreamFilter) HasScope() bool { return !f.Scope.Equal(Scope{}) }

// Narrowed reports whether the filter has a condition besides its Scope.
func (f StreamFilter) Narrowed() bool {
	return f.Category != "" || f.Actor != "" || f.PullRequest != PullRequest{}
}

// Apply returns the events that satisfy the filter, in their given order.
func (f StreamFilter) Apply(events []ScopedEvent) []ScopedEvent {
	if !f.Active() {
		return events
	}
	scoped, scope := f.HasScope(), f.Scope.Identity()
	matched := make([]ScopedEvent, 0, len(events))
	for _, event := range events {
		inScope := !scoped || slices.ContainsFunc(event.Memberships, func(membership ScopeMembership) bool {
			return membership.Scope.Identity() == scope && membership.Membership.Kind() != MembershipNotMember
		})
		if inScope && f.keeps(event.Event) {
			matched = append(matched, event)
		}
	}
	return matched
}

// keeps reports whether the event satisfies every condition besides the Scope.
func (f StreamFilter) keeps(event Event) bool {
	return (f.Category == "" || event.Category == f.Category) &&
		(f.Actor == "" || strings.EqualFold(event.Actor, f.Actor)) &&
		(f.PullRequest == PullRequest{} || event.PullRequest().equal(f.PullRequest))
}
