package urlparse

import (
	"testing"

	"github.com/bigwhite/issue2md/pkg/models"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    *models.ParsedURL
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid issue URL",
			url:  "https://github.com/owner/repo/issues/42",
			want: &models.ParsedURL{
				Owner:  "owner",
				Repo:   "repo",
				Type:   models.ResourceIssue,
				Number: 42,
			},
		},
		{
			name: "valid PR URL",
			url:  "https://github.com/owner/repo/pull/101",
			want: &models.ParsedURL{
				Owner:  "owner",
				Repo:   "repo",
				Type:   models.ResourcePullRequest,
				Number: 101,
			},
		},
		{
			name: "valid Discussion URL",
			url:  "https://github.com/owner/repo/discussions/15",
			want: &models.ParsedURL{
				Owner:  "owner",
				Repo:   "repo",
				Type:   models.ResourceDiscussion,
				Number: 15,
			},
		},
		{
			name:    "missing issue number",
			url:     "https://github.com/owner/repo/issues/",
			wantErr: true,
			errMsg:  "could not parse issue number",
		},
		{
			name:    "unsupported host",
			url:     "https://gitlab.com/owner/repo/issues/1",
			wantErr: true,
			errMsg:  "unsupported host",
		},
		{
			name:    "not a URL",
			url:     "not-a-url",
			wantErr: true,
			errMsg:  "invalid URL",
		},
		{
			name:    "empty URL",
			url:     "",
			wantErr: true,
			errMsg:  "empty URL",
		},
		{
			name:    "unsupported resource type",
			url:     "https://github.com/owner/repo/wiki/1",
			wantErr: true,
			errMsg:  "unsupported resource type",
		},
		{
			name:    "path too short",
			url:     "https://github.com/owner/repo",
			wantErr: true,
			errMsg:  "invalid GitHub URL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.url)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) expected an error, got nil", tt.url)
				}
				if tt.errMsg != "" {
					if !contains(err.Error(), tt.errMsg) {
						t.Errorf("Parse(%q) error = %v, want error containing %q", tt.url, err, tt.errMsg)
					}
				}
				return
			}

			if err != nil {
				t.Fatalf("Parse(%q) unexpected error: %v", tt.url, err)
			}

			if got.Owner != tt.want.Owner {
				t.Errorf("Owner = %q, want %q", got.Owner, tt.want.Owner)
			}
			if got.Repo != tt.want.Repo {
				t.Errorf("Repo = %q, want %q", got.Repo, tt.want.Repo)
			}
			if got.Type != tt.want.Type {
				t.Errorf("Type = %v, want %v", got.Type, tt.want.Type)
			}
			if got.Number != tt.want.Number {
				t.Errorf("Number = %d, want %d", got.Number, tt.want.Number)
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && searchSubstring(s, substr)
}

func searchSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
