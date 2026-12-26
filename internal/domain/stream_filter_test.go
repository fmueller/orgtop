package domain_test

import (
	"testing"

	"github.com/fmueller/orgtop/internal/domain"
)

// TestStreamFilterKeepsMemberAndUnknownEvents guards FR-003: a Scope condition
// keeps exactly the member and unknown events of that Scope.
func TestStreamFilterKeepsMemberAndUnknownEvents(t *testing.T) {
	repository := domain.NewRepositoryScope(mustParseRepository(t, "acme/web"))
	docs := pathScope(t, "acme/api", literal("docs"), separator(), recursive())
	src := pathScope(t, "acme/api", literal("src"), separator(), recursive())
	snapshot := domain.NewScopedSnapshot(mustScopeSet(t, repository, docs, src), []domain.ScopedActivity{
		scopedActivity(t, "acme/api",
			pushEvidence(t, "both", 9, "acme/api", complete(t, "src/main.go", "docs/readme.md")),
			pushEvidence(t, "docs", 8, "acme/api", complete(t, "docs/readme.md")),
			pushEvidence(t, "undecided", 6, "acme/api", domain.DeniedOutcome("forbidden")),
			pushEvidence(t, "src", 5, "acme/api", complete(t, "src/main.go")),
			pushEvidence(t, "neither", 4, "acme/api", complete(t, "go.mod")),
		),
		scopedActivity(t, "acme/web", pushEvidence(t, "web", 7, "acme/web", complete(t, "src/main.go"))),
	})

	cases := []struct {
		name   string
		filter domain.StreamFilter
		want   []string
	}{
		{name: "no condition", want: []string{"both", "docs", "web", "undecided", "src"}},
		{name: "path Scope", filter: domain.StreamFilter{Scope: src}, want: []string{"both", "undecided", "src"}},
		{name: "overlapping path Scope", filter: domain.StreamFilter{Scope: docs}, want: []string{"both", "docs", "undecided"}},
		{name: "repository Scope", filter: domain.StreamFilter{Scope: repository}, want: []string{"web"}},
		{name: "Scope outside the selection", filter: domain.StreamFilter{Scope: domain.NewRepositoryScope(mustParseRepository(t, "acme/api"))}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertIDs(t, eventsOf(testCase.filter.Apply(snapshot.StreamEvents())), testCase.want)
		})
	}
}

// TestStreamFilterCombinesConditions guards FR-005: an event must satisfy every
// condition, actors match in any letter case, and a pull request is identified by
// its repository and number together.
func TestStreamFilterCombinesConditions(t *testing.T) {
	event := func(id string, minute int, repository, actor string, category domain.Category, kind domain.EntityKind, ref string) domain.EventEvidence {
		event := testEvent(t, id, minute, repository, category, kind)
		event.Actor, event.EntityRef = actor, ref
		return evidenceOf(event, complete(t, "src/main.go"))
	}
	const review, comment = domain.CategoryReview, domain.CategoryComment
	const pullRequest = domain.EntityPullRequest
	api := domain.NewRepositoryScope(mustParseRepository(t, "acme/api"))
	web := domain.NewRepositoryScope(mustParseRepository(t, "acme/web"))
	snapshot := domain.NewScopedSnapshot(mustScopeSet(t, api, web), []domain.ScopedActivity{
		scopedActivity(t, "acme/api",
			event("review-42", 9, "acme/api", "alice", review, pullRequest, "#42"),
			event("comment-42", 8, "acme/api", "Alice", comment, pullRequest, "#42"),
			event("bob-42", 7, "acme/api", "bob", review, pullRequest, "#42"),
			event("review-43", 6, "acme/api", "ALICE", review, pullRequest, "#43"),
			event("issue-42", 5, "acme/api", "alice", domain.CategoryOther, domain.EntityOther, "#42"),
			event("anonymous", 4, "acme/api", "", domain.CategoryPush, domain.EntityCommit, ""),
			event("numberless", 3, "acme/api", "carol", domain.CategoryPullRequest, pullRequest, ""),
		),
		scopedActivity(t, "acme/web", event("web-42", 2, "acme/web", "alice", review, pullRequest, "#42")),
	})
	number42 := domain.PullRequest{Repository: mustParseRepository(t, "Acme/API"), Ref: "#42"}

	cases := []struct {
		name   string
		filter domain.StreamFilter
		want   []string
	}{
		{name: "category", filter: domain.StreamFilter{Category: review}, want: []string{"review-42", "bob-42", "review-43", "web-42"}},
		{name: "actor", filter: domain.StreamFilter{Actor: "aLice"}, want: []string{"review-42", "comment-42", "review-43", "issue-42", "web-42"}},
		{name: "pull request", filter: domain.StreamFilter{PullRequest: number42}, want: []string{"review-42", "comment-42", "bob-42"}},
		{name: "Scope and category", filter: domain.StreamFilter{Scope: api, Category: review}, want: []string{"review-42", "bob-42", "review-43"}},
		{name: "every condition", filter: domain.StreamFilter{Scope: api, Category: review, Actor: "alice", PullRequest: number42}, want: []string{"review-42"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertIDs(t, eventsOf(testCase.filter.Apply(snapshot.StreamEvents())), testCase.want)
		})
	}
}
