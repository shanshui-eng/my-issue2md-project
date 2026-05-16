package github

import (
	"context"
	"fmt"
	"net/http"

	"github.com/bigwhite/issue2md/pkg/models"
	gh "github.com/google/go-github/v68/github"
)

// Client fetches GitHub Issues, PRs, and Discussions via the GitHub API.
type Client struct {
	restClient *gh.Client
	httpClient *http.Client
	token      string
	graphqlURL string // default https://api.github.com/graphql; overridden in tests
}

// NewClient creates a new GitHub API client. If token is non-empty it is
// used for authentication (Bearer token). Pass an empty string for
// unauthenticated access (public repositories only).
func NewClient(token string) *Client {
	restClient := gh.NewClient(nil)
	if token != "" {
		restClient = restClient.WithAuthToken(token)
	}

	return &Client{
		restClient: restClient,
		httpClient: &http.Client{},
		token:      token,
		graphqlURL: "https://api.github.com/graphql",
	}
}

// Fetch dispatches to the correct API call based on the resource type.
func (c *Client) Fetch(ctx context.Context, parsed *models.ParsedURL) (*models.IssueData, error) {
	switch parsed.Type {
	case models.ResourceIssue:
		return c.fetchIssue(ctx, parsed.Owner, parsed.Repo, parsed.Number)
	case models.ResourcePullRequest:
		return c.fetchPullRequest(ctx, parsed.Owner, parsed.Repo, parsed.Number)
	case models.ResourceDiscussion:
		return c.fetchDiscussion(ctx, parsed.Owner, parsed.Repo, parsed.Number)
	default:
		return nil, fmt.Errorf("unknown resource type: %v", parsed.Type)
	}
}
