// Package converter renders IssueData into GitHub Flavored Markdown.
package converter

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bigwhite/issue2md/pkg/models"
)

// userMentionRE matches @username without matching email addresses.
var userMentionRE = regexp.MustCompile(`(?:^|\s)@([a-zA-Z0-9](?:[a-zA-Z0-9-]*[a-zA-Z0-9])?)`)

// Convert renders an IssueData struct into a complete Markdown document.
func Convert(data *models.IssueData, opts models.ConverterOptions) (string, error) {
	var sb strings.Builder

	writeFrontMatter(&sb, data)

	// Title
	sb.WriteString(fmt.Sprintf("# %s\n\n", data.Title))

	// Body
	body := data.Body
	if opts.EnableUserLinks {
		body = linkifyUsers(body)
	}
	sb.WriteString(body)
	sb.WriteString("\n")

	// Reactions on body (before comments)
	if opts.EnableReactions && data.Reaction != nil {
		writeReactions(&sb, data.Reaction)
		sb.WriteString("\n")
	}

	// Comments
	if len(data.Comments) > 0 {
		sb.WriteString("\n---\n\n## Comments\n\n")
		for i, c := range data.Comments {
			if c.IsAnswer {
				sb.WriteString("> **✅ Accepted Answer**\n\n")
			}

			commentBody := c.Body
			if opts.EnableUserLinks {
				commentBody = linkifyUsers(commentBody)
			}

			sb.WriteString(fmt.Sprintf("### %s (%s)\n\n", c.Author, c.CreatedAt.Format("2006-01-02T15:04:05Z")))
			sb.WriteString(commentBody)
			sb.WriteString("\n")

			if opts.EnableReactions && c.Reaction != nil {
				sb.WriteString("\n")
				writeReactions(&sb, c.Reaction)
			}

			if i < len(data.Comments)-1 {
				sb.WriteString("\n---\n\n")
			}
		}
	}

	return sb.String(), nil
}

func linkifyUsers(body string) string {
	return userMentionRE.ReplaceAllStringFunc(body, func(match string) string {
		// Preserve the leading character (space or start-of-string anchor match)
		prefix := ""
		if match[0] == ' ' || match[0] == '\n' || match[0] == '\t' {
			prefix = string(match[0])
			match = strings.TrimLeft(match, " \t\n")
		}
		username := match[1:] // strip the @
		return fmt.Sprintf("%s[@%s](https://github.com/%s)", prefix, username, username)
	})
}

var reactionNames = []struct {
	emoji     string
	fieldName string
}{
	{"👍", "ThumbsUp"},
	{"👎", "ThumbsDown"},
	{"😄", "Laugh"},
	{"🎉", "Hooray"},
	{"😕", "Confused"},
	{"❤️", "Heart"},
	{"🚀", "Rocket"},
	{"👀", "Eyes"},
}

func writeReactions(sb *strings.Builder, r *models.Reaction) {
	counts := map[string]int{
		"ThumbsUp":   r.ThumbsUp,
		"ThumbsDown": r.ThumbsDown,
		"Laugh":      r.Laugh,
		"Hooray":     r.Hooray,
		"Confused":   r.Confused,
		"Heart":      r.Heart,
		"Rocket":     r.Rocket,
		"Eyes":       r.Eyes,
	}

	var parts []string
	for _, rn := range reactionNames {
		parts = append(parts, fmt.Sprintf("%s %d", rn.emoji, counts[rn.fieldName]))
	}
	sb.WriteString("> Reactions: ")
	sb.WriteString(strings.Join(parts, " | "))
	sb.WriteString("\n")
}
