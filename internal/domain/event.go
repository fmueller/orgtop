package domain

import (
	"slices"
	"strings"
	"time"
)

// Category classifies a normalized event for aggregation and display.
type Category string

// v0.1.0 event categories.
const (
	CategoryPush        Category = "push"
	CategoryPullRequest Category = "pull_request"
	CategoryReview      Category = "review"
	CategoryComment     Category = "comment"
	CategoryOther       Category = "other"
)

// EntityKind names the kind of thing an event refers to.
type EntityKind string

// v0.1.0 entity kinds.
const (
	EntityRepository  EntityKind = "repository"
	EntityCommit      EntityKind = "commit"
	EntityPullRequest EntityKind = "pull_request"
	EntityOther       EntityKind = "other"
)

// Event is a source-independent OrgTop occurrence. Actor, EntityRef, Link,
// and Description are optional detail; ID, OccurredAt, Repository, Category, and
// EntityKind are always populated by a successful normalization.
type Event struct {
	// ID is the stable source event ID used for deduplication.
	ID string
	// OccurredAt is the instant the event happened at the source.
	OccurredAt time.Time
	// Repository is the canonical repository the event belongs to.
	Repository Repository
	// Actor is the optional human-readable originator.
	Actor string
	// Category classifies the event.
	Category Category
	// EntityKind names the kind of entity the event refers to.
	EntityKind EntityKind
	// EntityRef is the optional reference to that entity.
	EntityRef string
	// Link is the optional finished address of that entity at the source.
	Link string
	// Description is concise human-readable detail.
	Description string
	// Evidence names the changed-file evidence this event needs before its path
	// membership can be decided. It is always populated by a successful
	// normalization; an event with no supported evidence form carries a settled
	// unsupported descriptor rather than a zero value.
	Evidence EvidenceDescriptor
}

// PullRequest identifies one pull request. Its number alone does not, because
// every repository counts its own.
type PullRequest struct {
	Repository Repository
	// Ref is the reference an event carries as its EntityRef.
	Ref string
}

// equal reports whether both name the same pull request.
func (p PullRequest) equal(other PullRequest) bool {
	return p.Ref == other.Ref && p.Repository.Key() == other.Repository.Key()
}

// PullRequest returns the pull request the event refers to, or the zero one when
// it refers to none or the source gave no reference.
func (e Event) PullRequest() PullRequest {
	if e.EntityKind != EntityPullRequest || e.EntityRef == "" {
		return PullRequest{}
	}
	return PullRequest{Repository: e.Repository, Ref: e.EntityRef}
}

// Deduplicate returns the events with repeated source event IDs removed, keeping
// the first occurrence of each ID and the input order. The input is not modified.
func Deduplicate(events []Event) []Event {
	if len(events) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(events))
	unique := make([]Event, 0, len(events))
	for _, event := range events {
		if _, duplicate := seen[event.ID]; duplicate {
			continue
		}
		seen[event.ID] = struct{}{}
		unique = append(unique, event)
	}
	return unique
}

// SortByRecency returns the events ordered by timestamp descending and then by
// source event ID ascending. The input is not modified.
func SortByRecency(events []Event) []Event {
	if len(events) == 0 {
		return nil
	}
	sorted := slices.Clone(events)
	slices.SortStableFunc(sorted, func(a, b Event) int {
		if byRecency := b.OccurredAt.Compare(a.OccurredAt); byRecency != 0 {
			return byRecency
		}
		return strings.Compare(a.ID, b.ID)
	})
	return sorted
}
