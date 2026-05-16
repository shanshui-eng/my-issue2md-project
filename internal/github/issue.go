package github

import (
	"context"
	"fmt"
	"sort"

	"github.com/bigwhite/issue2md/pkg/models"
	gh "github.com/google/go-github/v68/github"
)

func (c *Client) fetchIssue(ctx context.Context, owner, repo string, number int) (*models.IssueData, error) {
	issue, _, err := c.restClient.Issues.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("fetch issue %s/%s#%d: %w", owner, repo, number, err)
	}

	data := issueToData(issue)

	// Fetch all comments with pagination.
	opts := &gh.IssueListCommentsOptions{
		ListOptions: gh.ListOptions{PerPage: 100},
	}
	for {
		comments, resp, err := c.restClient.Issues.ListComments(ctx, owner, repo, number, opts)
		if err != nil {
			return nil, fmt.Errorf("fetch comments for %s/%s#%d: %w", owner, repo, number, err)
		}
		for _, c := range comments {
			data.Comments = append(data.Comments, models.Comment{
				Author:    c.GetUser().GetLogin(),
				Body:      c.GetBody(),
				CreatedAt: c.GetCreatedAt().Time,
			})
		}
		if resp.NextPage == 0 {
			break
		}
		opts.Page = resp.NextPage
	}

	return data, nil
}

func (c *Client) fetchPullRequest(ctx context.Context, owner, repo string, number int) (*models.IssueData, error) {
	pr, _, err := c.restClient.PullRequests.Get(ctx, owner, repo, number)
	if err != nil {
		return nil, fmt.Errorf("fetch PR %s/%s#%d: %w", owner, repo, number, err)
	}

	data := &models.IssueData{
		Title:     pr.GetTitle(),
		Author:    pr.GetUser().GetLogin(),
		State:     pr.GetState(),
		CreatedAt: pr.GetCreatedAt().Time,
		UpdatedAt: pr.GetUpdatedAt().Time,
		Body:      pr.GetBody(),
		URL:       pr.GetHTMLURL(),
		Base:      pr.GetBase().GetRef(),
		Head:      pr.GetHead().GetRef(),
	}
	if pr.GetMerged() {
		data.State = "merged"
	}
	for _, label := range pr.Labels {
		data.Labels = append(data.Labels, label.GetName())
	}

	var allComments []models.Comment

	// Fetch issue comments (general PR discussion).
	issueOpts := &gh.IssueListCommentsOptions{
		ListOptions: gh.ListOptions{PerPage: 100},
	}
	for {
		comments, resp, err := c.restClient.Issues.ListComments(ctx, owner, repo, number, issueOpts)
		if err != nil {
			return nil, fmt.Errorf("fetch PR comments: %w", err)
		}
		for _, c := range comments {
			allComments = append(allComments, models.Comment{
				Author:    c.GetUser().GetLogin(),
				Body:      c.GetBody(),
				CreatedAt: c.GetCreatedAt().Time,
			})
		}
		if resp.NextPage == 0 {
			break
		}
		issueOpts.Page = resp.NextPage
	}

	// Fetch review comments (inline code review).
	reviewOpts := &gh.PullRequestListCommentsOptions{
		ListOptions: gh.ListOptions{PerPage: 100},
	}
	for {
		comments, resp, err := c.restClient.PullRequests.ListComments(ctx, owner, repo, number, reviewOpts)
		if err != nil {
			return nil, fmt.Errorf("fetch PR review comments: %w", err)
		}
		for _, c := range comments {
			allComments = append(allComments, models.Comment{
				Author:    c.GetUser().GetLogin(),
				Body:      c.GetBody(),
				CreatedAt: c.GetCreatedAt().Time,
			})
		}
		if resp.NextPage == 0 {
			break
		}
		reviewOpts.Page = resp.NextPage
	}

	// Merge and sort chronologically.
	sort.Slice(allComments, func(i, j int) bool {
		return allComments[i].CreatedAt.Before(allComments[j].CreatedAt)
	})
	data.Comments = allComments

	return data, nil
}

func issueToData(issue *gh.Issue) *models.IssueData {
	data := &models.IssueData{
		Title:     issue.GetTitle(),
		Author:    issue.GetUser().GetLogin(),
		State:     issue.GetState(),
		CreatedAt: issue.GetCreatedAt().Time,
		UpdatedAt: issue.GetUpdatedAt().Time,
		Body:      issue.GetBody(),
		URL:       issue.GetHTMLURL(),
	}

	for _, label := range issue.Labels {
		data.Labels = append(data.Labels, label.GetName())
	}
	for _, assignee := range issue.Assignees {
		data.Assignees = append(data.Assignees, assignee.GetLogin())
	}
	if issue.Milestone != nil {
		data.Milestone = issue.Milestone.GetTitle()
	}

	return data
}
