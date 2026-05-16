package converter

import (
	"strings"
	"testing"
	"time"

	"github.com/bigwhite/issue2md/pkg/models"
)

func makeTestData() *models.IssueData {
	created, _ := time.Parse(time.RFC3339, "2026-01-15T10:30:00Z")
	updated, _ := time.Parse(time.RFC3339, "2026-05-01T08:00:00Z")
	commentTime1, _ := time.Parse(time.RFC3339, "2026-01-16T09:30:00Z")
	commentTime2, _ := time.Parse(time.RFC3339, "2026-01-16T10:00:00Z")

	return &models.IssueData{
		Title:     "Add retry logic to HTTP client",
		Author:    "dev-user",
		State:     "open",
		CreatedAt: created,
		UpdatedAt: updated,
		Labels:    []string{"enhancement", "help-wanted"},
		URL:       "https://github.com/acme/project/issues/42",
		Body:      "We need to add retry logic.\n\n```go\nclient := NewRetryClient()\n```",
		Assignees: []string{"dev-user"},
		Milestone: "v2.0",
		Comments: []models.Comment{
			{Author: "reviewer-1", Body: "Should we make this configurable?", CreatedAt: commentTime1},
			{Author: "dev-user", Body: "Good point.", CreatedAt: commentTime2},
		},
	}
}

func TestConvert(t *testing.T) {
	tests := []struct {
		name string
		data *models.IssueData
		opts models.ConverterOptions
		// checks are substrings that must appear in the output
		contains    []string
		notContains []string
	}{
		// ----- Front Matter Tests (TC-07, TC-08) -----
		{
			name: "Issue with all fields",
			data: makeTestData(),
			contains: []string{
				"---",
				"title: Add retry logic to HTTP client",
				"author: dev-user",
				"state: open",
				"created_at: 2026-01-15T10:30:00Z",
				"updated_at: 2026-05-01T08:00:00Z",
				"labels:",
				"  - enhancement",
				"  - help-wanted",
				"url: https://github.com/acme/project/issues/42",
				"assignees:",
				"  - dev-user",
				"milestone: v2.0",
			},
		},
		{
			name: "Issue without milestone",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Milestone = ""
				return d
			}(),
			notContains: []string{"milestone:"},
		},
		{
			name: "Issue without labels",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Labels = nil
				return d
			}(),
			contains: []string{"labels: []"},
		},
		// ----- PR Test (TC-10) -----
		{
			name: "PR with base and head",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Assignees = nil
				d.Milestone = ""
				d.Base = "main"
				d.Head = "fix/nil-pointer-cache"
				return d
			}(),
			contains: []string{
				"base: main",
				"head: fix/nil-pointer-cache",
			},
			notContains: []string{
				"assignees:",
				"milestone:",
			},
		},
		// ----- Discussion Test (TC-11) -----
		{
			name: "Discussion with category",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Assignees = nil
				d.Milestone = ""
				d.Category = "Q&A"
				return d
			}(),
			contains:    []string{"category: Q&A"},
			notContains: []string{"assignees:", "base:", "head:"},
		},
		// ----- Body & Comments (TC-09) -----
		{
			name: "Body and comments rendered",
			data: makeTestData(),
			contains: []string{
				"# Add retry logic to HTTP client",
				"We need to add retry logic.",
				"```go",
				"## Comments",
				"### reviewer-1",
				"Should we make this configurable?",
				"### dev-user",
				"Good point.",
			},
		},
		// ----- Discussion Answer (TC-11) -----
		{
			name: "Discussion with accepted answer",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Assignees = nil
				d.Milestone = ""
				d.Category = "Q&A"
				d.Comments[0].IsAnswer = true
				return d
			}(),
			contains: []string{"> **✅ Accepted Answer**"},
		},
		// ----- No Comments -----
		{
			name: "No comments section when empty",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Comments = nil
				return d
			}(),
			notContains: []string{"## Comments"},
		},
		// ----- User Links (TC-12, TC-13) -----
		{
			name: "User links disabled by default",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Body = "asked by @dev-user and @reviewer-1"
				return d
			}(),
			contains:    []string{"@dev-user", "@reviewer-1"},
			notContains: []string{"https://github.com/dev-user"},
		},
		{
			name: "User links enabled",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Body = "asked by @dev-user"
				d.Comments[0].Body = "cc @reviewer-1"
				return d
			}(),
			opts: models.ConverterOptions{EnableUserLinks: true},
			contains: []string{
				"[@dev-user](https://github.com/dev-user)",
				"[@reviewer-1](https://github.com/reviewer-1)",
			},
		},
		// ----- Reactions (TC-14) -----
		{
			name: "Reactions disabled by default",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Reaction = &models.Reaction{ThumbsUp: 5, Rocket: 3}
				return d
			}(),
			notContains: []string{"> Reactions:"},
		},
		{
			name: "Reactions enabled",
			data: func() *models.IssueData {
				d := makeTestData()
				d.Reaction = &models.Reaction{ThumbsUp: 12, ThumbsDown: 0, Laugh: 3, Hooray: 5, Confused: 0, Heart: 2, Rocket: 1, Eyes: 8}
				d.Comments[0].Reaction = &models.Reaction{ThumbsUp: 5}
				d.Comments[1].Reaction = &models.Reaction{ThumbsUp: 3, Hooray: 1}
				return d
			}(),
			opts: models.ConverterOptions{EnableReactions: true},
			contains: []string{
				"> Reactions:",
				"\U0001F44D 12",
				"\U0001F44D 5",
				"\U0001F44D 3",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Convert(tt.data, tt.opts)
			if err != nil {
				t.Fatalf("Convert() unexpected error: %v", err)
			}

			for _, want := range tt.contains {
				if !strings.Contains(result, want) {
					t.Errorf("output missing %q\n--- output ---\n%s", want, result)
				}
			}

			for _, notWant := range tt.notContains {
				if strings.Contains(result, notWant) {
					t.Errorf("output should NOT contain %q\n--- output ---\n%s", notWant, result)
				}
			}
		})
	}
}
