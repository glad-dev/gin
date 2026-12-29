package shared

import (
	"strings"
	"testing"

	"github.com/glad-dev/gin/issues/discussion"

	"github.com/charmbracelet/lipgloss"
)

func TestPrettyPrintIssueFrameWidth(t *testing.T) {
	details := discussion.Details{
		Title:       "Issue",
		Description: "Description 😀",
		Discussion: []discussion.Comment{
			{Body: "Looks good 👩‍💻"},
			{
				Body:     strings.Repeat("long comment ", 8),
				Comments: []discussion.Comment{{Body: "Reply ❤️"}},
			},
		},
	}

	for _, width := range []int{60, 80} {
		out := PrettyPrintIssue(&details, width, 1)
		for _, text := range []string{"😀", "👩‍💻", "❤️"} {
			if !strings.Contains(out, text) {
				t.Errorf("width %d: missing %q", width, text)
			}
		}

		for i, line := range strings.Split(out, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			if got := lipgloss.Width(line); got != width {
				t.Errorf("line %d spans %d columns, want %d: %q", i+1, got, width, line)
				break
			}
		}
	}
}
