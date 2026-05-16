// Package urlparse parses GitHub URLs and extracts structured information.
package urlparse

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/bigwhite/issue2md/pkg/models"
)

// Parse extracts owner, repo, resource type, and number from a GitHub URL.
// It returns an error if the URL is not a valid GitHub Issue, PR, or Discussion URL.
func Parse(rawURL string) (*models.ParsedURL, error) {
	if rawURL == "" {
		return nil, fmt.Errorf("empty URL")
	}

	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("could not parse URL: %w", err)
	}

	if u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("invalid URL: %q", rawURL)
	}

	if u.Host != "github.com" {
		return nil, fmt.Errorf("unsupported host: %s (only github.com is supported)", u.Host)
	}

	// path should be /owner/repo/{issues,pull,discussions}/number
	// Split and filter empty segments (from leading/trailing slashes).
	segments := strings.Split(u.Path, "/")
	var parts []string
	for _, s := range segments {
		if s != "" {
			parts = append(parts, s)
		}
	}
	if len(parts) < 3 {
		return nil, fmt.Errorf("invalid GitHub URL: expected /owner/repo/{issues,pull,discussions}/number, got %q", u.Path)
	}

	owner := parts[0]
	repo := parts[1]
	kind := parts[2]

	if len(parts) < 4 || parts[3] == "" {
		return nil, fmt.Errorf("invalid GitHub URL: could not parse issue number from %q", u.Path)
	}
	numberStr := parts[3]

	number, err := strconv.Atoi(numberStr)
	if err != nil {
		return nil, fmt.Errorf("invalid GitHub URL: could not parse issue number %q: %w", numberStr, err)
	}

	var resourceType models.ResourceType
	switch kind {
	case "issues":
		resourceType = models.ResourceIssue
	case "pull":
		resourceType = models.ResourcePullRequest
	case "discussions":
		resourceType = models.ResourceDiscussion
	default:
		return nil, fmt.Errorf("unsupported resource type %q: expected issues, pull, or discussions", kind)
	}

	return &models.ParsedURL{
		Owner:  owner,
		Repo:   repo,
		Type:   resourceType,
		Number: number,
	}, nil
}
