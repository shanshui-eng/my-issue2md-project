package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/bigwhite/issue2md/pkg/models"
)

const discussionQuery = `
query($owner: String!, $repo: String!, $number: Int!) {
  repository(owner: $owner, name: $repo) {
    discussion(number: $number) {
      title
      body
      author { login }
      createdAt
      updatedAt
      category { name }
      answer {
        body
        author { login }
        createdAt
      }
      reactions {
        THUMBS_UP THUMBS_DOWN LAUGH HOORAY CONFUSED HEART ROCKET EYES
      }
      comments(first: 100) {
        nodes {
          body
          author { login }
          createdAt
          reactions {
            THUMBS_UP THUMBS_DOWN LAUGH HOORAY CONFUSED HEART ROCKET EYES
          }
        }
        pageInfo {
          hasNextPage
          endCursor
        }
      }
    }
  }
}`

func (c *Client) fetchDiscussion(ctx context.Context, owner, repo string, number int) (*models.IssueData, error) {
	reqBody := graphQLRequest{
		Query: discussionQuery,
		Variables: graphQLVars{
			Owner:  owner,
			Repo:   repo,
			Number: number,
		},
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal GraphQL request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", c.graphqlURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("create GraphQL request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		httpReq.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("GraphQL request failed: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read GraphQL response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GraphQL API returned %d: %s", resp.StatusCode, string(respBytes))
	}

	var gqlResp discussionResponse
	if err := json.Unmarshal(respBytes, &gqlResp); err != nil {
		return nil, fmt.Errorf("unmarshal GraphQL response: %w", err)
	}

	if len(gqlResp.Errors) > 0 {
		return nil, fmt.Errorf("GraphQL errors: %s", gqlResp.Errors[0].Message)
	}

	d := gqlResp.Data.Repository.Discussion

	data := &models.IssueData{
		Title:     d.Title,
		Author:    d.Author.Login,
		State:     "open", // Discussions don't have a simple open/closed state in the same way
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
		Body:      d.Body,
		URL:       fmt.Sprintf("https://github.com/%s/%s/discussions/%d", owner, repo, number),
		Category:  d.Category.Name,
	}

	// Map comments
	for _, c := range d.Comments.Nodes {
		data.Comments = append(data.Comments, models.Comment{
			Author:    c.Author.Login,
			Body:      c.Body,
			CreatedAt: c.CreatedAt,
		})
	}

	// Mark the accepted answer by matching author + body content.
	// GitHub's discussion answer is a flattened copy of the answer comment,
	// not a pointer to a specific comment node. We match on author + body prefix.
	if d.Answer != nil {
		for i := range data.Comments {
			if data.Comments[i].Author == d.Answer.Author.Login &&
				data.Comments[i].Body == d.Answer.Body {
				data.Comments[i].IsAnswer = true
				break
			}
		}
	}

	return data, nil
}
