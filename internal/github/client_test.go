package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bigwhite/issue2md/pkg/models"
	gh "github.com/google/go-github/v68/github"
)

// newTestClient creates a Client whose go-github REST client talks to the test server.
func newTestClient(srv *httptest.Server, token string) *Client {
	restClient := gh.NewClient(srv.Client())
	baseURL, _ := url.Parse(srv.URL + "/")
	restClient.BaseURL = baseURL
	restClient.UploadURL = baseURL
	return &Client{
		restClient: restClient,
		httpClient: srv.Client(),
		token:      token,
	}
}

func loadFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("failed to load fixture %s: %v", name, err)
	}
	return data
}

func TestClient_Fetch_Issue(t *testing.T) {
	issueJSON := loadFixture(t, "issue.json")
	commentsJSON := loadFixture(t, "issue_comments.json")

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/acme/project/issues/42", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(issueJSON)
	})
	mux.HandleFunc("/repos/acme/project/issues/42/comments", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(commentsJSON)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newTestClient(srv, "")

	ctx := context.Background()
	parsed := &models.ParsedURL{
		Owner:  "acme",
		Repo:   "project",
		Type:   models.ResourceIssue,
		Number: 42,
	}

	data, err := client.Fetch(ctx, parsed)
	if err != nil {
		t.Fatalf("Fetch() unexpected error: %v", err)
	}

	// Common fields
	if data.Title != "Add retry logic to HTTP client" {
		t.Errorf("Title = %q, want %q", data.Title, "Add retry logic to HTTP client")
	}
	if data.Author != "dev-user" {
		t.Errorf("Author = %q, want %q", data.Author, "dev-user")
	}
	if data.State != "open" {
		t.Errorf("State = %q, want %q", data.State, "open")
	}
	if data.URL != "https://github.com/acme/project/issues/42" {
		t.Errorf("URL = %q, want %q", data.URL, "https://github.com/acme/project/issues/42")
	}

	if len(data.Labels) != 2 {
		t.Errorf("got %d labels, want 2", len(data.Labels))
	} else {
		if data.Labels[0] != "enhancement" {
			t.Errorf("Labels[0] = %q, want %q", data.Labels[0], "enhancement")
		}
		if data.Labels[1] != "help-wanted" {
			t.Errorf("Labels[1] = %q, want %q", data.Labels[1], "help-wanted")
		}
	}

	if len(data.Assignees) != 1 || data.Assignees[0] != "dev-user" {
		t.Errorf("Assignees = %v, want [dev-user]", data.Assignees)
	}
	if data.Milestone != "v2.0" {
		t.Errorf("Milestone = %q, want %q", data.Milestone, "v2.0")
	}

	wantCreated, _ := time.Parse(time.RFC3339, "2026-01-15T10:30:00Z")
	if !data.CreatedAt.Equal(wantCreated) {
		t.Errorf("CreatedAt = %v, want %v", data.CreatedAt, wantCreated)
	}

	// Comments: 3, chronological
	if len(data.Comments) != 3 {
		t.Fatalf("got %d comments, want 3", len(data.Comments))
	}
	if data.Comments[0].Author != "reviewer-1" {
		t.Errorf("Comments[0].Author = %q, want reviewer-1", data.Comments[0].Author)
	}
	if data.Comments[1].Author != "dev-user" {
		t.Errorf("Comments[1].Author = %q, want dev-user", data.Comments[1].Author)
	}
	if data.Comments[2].Author != "contributor-3" {
		t.Errorf("Comments[2].Author = %q, want contributor-3", data.Comments[2].Author)
	}
	if data.Comments[0].CreatedAt.After(data.Comments[1].CreatedAt) {
		t.Error("comments not in chronological order")
	}
}

func TestClient_Fetch_PullRequest(t *testing.T) {
	prJSON := loadFixture(t, "pr.json")
	issueCommentsJSON := loadFixture(t, "pr_comments.json")
	reviewCommentsJSON := loadFixture(t, "review_comments.json")

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/acme/project/pulls/101", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(prJSON)
	})
	// PR issue comments
	mux.HandleFunc("/repos/acme/project/issues/101/comments", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(issueCommentsJSON)
	})
	// PR review comments
	mux.HandleFunc("/repos/acme/project/pulls/101/comments", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(reviewCommentsJSON)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := newTestClient(srv, "")

	parsed := &models.ParsedURL{
		Owner:  "acme",
		Repo:   "project",
		Type:   models.ResourcePullRequest,
		Number: 101,
	}

	data, err := client.Fetch(context.Background(), parsed)
	if err != nil {
		t.Fatalf("Fetch() unexpected error: %v", err)
	}

	// PR-specific fields
	if data.Base != "main" {
		t.Errorf("Base = %q, want main", data.Base)
	}
	if data.Head != "fix/nil-pointer-cache" {
		t.Errorf("Head = %q, want fix/nil-pointer-cache", data.Head)
	}
	if data.State != "merged" {
		t.Errorf("State = %q, want merged", data.State)
	}

	// PR should NOT have assignees
	if len(data.Assignees) != 0 {
		t.Errorf("Assignees should be empty for PR, got %v", data.Assignees)
	}
	// PR should NOT have milestone
	if data.Milestone != "" {
		t.Errorf("Milestone should be empty for PR, got %q", data.Milestone)
	}

	// Common fields
	if data.Title != "Fix: handle nil pointer in user cache" {
		t.Errorf("Title = %q", data.Title)
	}
	if data.Author != "fixer-bot" {
		t.Errorf("Author = %q", data.Author)
	}

	// Comments: 2 issue comments + 1 review comment = 3, chronological
	if len(data.Comments) != 3 {
		t.Fatalf("got %d comments, want 3", len(data.Comments))
	}
	// reviewer-2 (2026-02-20T15:30) → fixer-bot (2026-02-20T16:00) → reviewer-2 (2026-02-21T08:45)
	if data.Comments[0].Author != "reviewer-2" {
		t.Errorf("Comments[0].Author = %q, want reviewer-2", data.Comments[0].Author)
	}
	if data.Comments[1].Author != "fixer-bot" {
		t.Errorf("Comments[1].Author = %q, want fixer-bot", data.Comments[1].Author)
	}
	if data.Comments[2].Author != "reviewer-2" {
		t.Errorf("Comments[2].Author = %q, want reviewer-2", data.Comments[2].Author)
	}
	if !data.Comments[0].CreatedAt.Before(data.Comments[1].CreatedAt) {
		t.Error("comments not in chronological order (0 -> 1)")
	}
	if !data.Comments[1].CreatedAt.Before(data.Comments[2].CreatedAt) {
		t.Error("comments not in chronological order (1 -> 2)")
	}
}

func TestClient_Fetch_Discussion(t *testing.T) {
	discussionJSON := loadFixture(t, "discussion.json")

	mux := http.NewServeMux()
	mux.HandleFunc("/graphql", func(w http.ResponseWriter, r *http.Request) {
		// GraphQL always uses POST
		if r.Method != "POST" {
			t.Errorf("expected POST, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(discussionJSON)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	// For GraphQL we use a custom httpClient pointing at the test server.
	// But our Client also uses restClient for Fetch dispatch.
	// The Discussion path uses fetchDiscussion which uses raw HTTP.
	// We need to override the GraphQL endpoint URL.
	// We'll set an unexported field or add a test helper.
	client := newTestClient(srv, "")
	client.graphqlURL = srv.URL + "/graphql"

	parsed := &models.ParsedURL{
		Owner:  "acme",
		Repo:   "project",
		Type:   models.ResourceDiscussion,
		Number: 15,
	}

	data, err := client.Fetch(context.Background(), parsed)
	if err != nil {
		t.Fatalf("Fetch() unexpected error: %v", err)
	}

	// Discussion-specific fields
	if data.Category != "Q&A" {
		t.Errorf("Category = %q, want Q&A", data.Category)
	}

	// Common fields
	if data.Title != "Best practice for error handling in Go?" {
		t.Errorf("Title = %q, want %q", data.Title, "Best practice for error handling in Go?")
	}
	if data.Author != "learner" {
		t.Errorf("Author = %q, want learner", data.Author)
	}
	if data.State != "open" {
		t.Errorf("State = %q, want open", data.State)
	}

	// Comments: 4, chronological
	if len(data.Comments) != 4 {
		t.Fatalf("got %d comments, want 4", len(data.Comments))
	}
	if data.Comments[0].Author != "gopher-expert" {
		t.Errorf("Comments[0].Author = %q, want gopher-expert", data.Comments[0].Author)
	}
	if data.Comments[1].Author != "learner" {
		t.Errorf("Comments[1].Author = %q, want learner", data.Comments[1].Author)
	}

	// The answer comment (comment[1] "learner") should be marked as answer
	// Wait - looking at the fixture, the "answer" is authored by "gopher-expert"
	// and the content is the same as the first comment. But the Discussion answer
	// field returns the answer content separately — it's not directly linked to a
	// specific comment node. Our implementation matches by author+body.
	// Let me verify: the answer body starts with "The idiomatic approach..." which
	// matches comments[0] by "gopher-expert".
	if !data.Comments[0].IsAnswer {
		t.Error("Comments[0] should be marked as the accepted answer")
	}
	if data.Comments[1].IsAnswer {
		t.Error("Comments[1] should NOT be marked as answer")
	}

	// Check chronological order
	for i := 1; i < len(data.Comments); i++ {
		if !data.Comments[i-1].CreatedAt.Before(data.Comments[i].CreatedAt) {
			t.Errorf("comments not in chronological order at index %d -> %d", i-1, i)
		}
	}
}
