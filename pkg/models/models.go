// Package models defines the shared data types used across all internal packages.
// These types are importable by any package in the project.
package models

import "time"

// ResourceType identifies the type of GitHub resource from a URL.
type ResourceType int

const (
	ResourceIssue      ResourceType = iota // an Issue
	ResourcePullRequest                    // a Pull Request
	ResourceDiscussion                     // a Discussion
)

func (rt ResourceType) String() string {
	switch rt {
	case ResourceIssue:
		return "issue"
	case ResourcePullRequest:
		return "pull_request"
	case ResourceDiscussion:
		return "discussion"
	default:
		return "unknown"
	}
}

// ParsedURL holds the components extracted from a GitHub URL.
type ParsedURL struct {
	Owner  string       // organization or username
	Repo   string       // repository name
	Type   ResourceType // issue, pull_request, or discussion
	Number int          // the resource number
}

// Reaction holds the counts of each GitHub reaction type.
type Reaction struct {
	ThumbsUp   int // 👍 +1
	ThumbsDown int // 👎 -1
	Laugh      int // 😄 laugh
	Hooray     int // 🎉 hooray
	Confused   int // 😕 confused
	Heart      int // ❤️ heart
	Rocket     int // 🚀 rocket
	Eyes       int // 👀 eyes
}

// Comment represents a single comment or review comment.
type Comment struct {
	Author    string    // GitHub login
	Body      string    // markdown body
	CreatedAt time.Time // creation timestamp
	IsAnswer  bool      // true if marked as the accepted answer (Discussion only)
	Reaction  *Reaction // nil when reactions are unavailable or disabled
}

// IssueData is the unified, type-agnostic representation of a GitHub
// Issue, Pull Request, or Discussion. Fields that do not apply to the
// current resource type are left at their zero value.
type IssueData struct {
	// --- Common fields ---
	Title     string
	Author    string
	State     string    // "open", "closed", or "merged"
	CreatedAt time.Time
	UpdatedAt time.Time
	Labels    []string
	URL       string
	Body      string    // original markdown body
	Comments  []Comment // chronological (oldest first)
	Reaction  *Reaction // nil when reactions unavailable or disabled

	// --- Issue-specific ---
	Assignees []string // empty → omit from output
	Milestone string   // empty → omit from output

	// --- PR-specific ---
	Base string // target branch; empty → omit
	Head string // source branch; empty → omit

	// --- Discussion-specific ---
	Category string // category name; empty → omit
}

// ConverterOptions controls optional behaviours of the Markdown converter.
type ConverterOptions struct {
	EnableReactions bool // append reaction stats after each post
	EnableUserLinks bool // convert @username to clickable links
}
