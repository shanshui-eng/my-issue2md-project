package converter

import (
	"fmt"
	"strings"

	"github.com/bigwhite/issue2md/pkg/models"
)

func writeFrontMatter(sb *strings.Builder, data *models.IssueData) {
	sb.WriteString("---\n")
	writeField(sb, "title", data.Title)
	writeField(sb, "author", data.Author)
	writeField(sb, "state", data.State)
	writeTimeField(sb, "created_at", data.CreatedAt)
	writeTimeField(sb, "updated_at", data.UpdatedAt)
	writeLabels(sb, data.Labels)
	writeField(sb, "url", data.URL)

	if len(data.Assignees) > 0 {
		sb.WriteString("assignees:\n")
		for _, a := range data.Assignees {
			sb.WriteString(fmt.Sprintf("  - %s\n", a))
		}
	}
	if data.Milestone != "" {
		writeField(sb, "milestone", data.Milestone)
	}
	if data.Base != "" {
		writeField(sb, "base", data.Base)
	}
	if data.Head != "" {
		writeField(sb, "head", data.Head)
	}
	if data.Category != "" {
		writeField(sb, "category", data.Category)
	}

	sb.WriteString("---\n\n")
}

func writeField(sb *strings.Builder, key, value string) {
	sb.WriteString(fmt.Sprintf("%s: %s\n", key, value))
}

func writeTimeField(sb *strings.Builder, key string, t interface{ Format(string) string }) {
	sb.WriteString(fmt.Sprintf("%s: %s\n", key, t.Format("2006-01-02T15:04:05Z")))
}

func writeLabels(sb *strings.Builder, labels []string) {
	if len(labels) == 0 {
		sb.WriteString("labels: []\n")
		return
	}
	sb.WriteString("labels:\n")
	for _, l := range labels {
		sb.WriteString(fmt.Sprintf("  - %s\n", l))
	}
}
