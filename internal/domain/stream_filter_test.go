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
