// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// renderOwnedThread draws one comment by ada for a reader who may comment.
func renderOwnedThread(t *testing.T, viewer string, moderate bool) string {
	t.Helper()
	tmpl := Handler(nil).(*handler).templates["task.html"]
	data := taskView{
		Task:     core.Task{Ref: "infra-1"},
		Comments: []core.Comment{{ID: "c1", AuthorActorID: "ada", Body: "ship it"}},
		ViewerID: viewer, CanComment: true, CanModerate: moderate,
		Names: actorNames{labels: map[string]string{"ada": "@ada", "bob": "@bob"}},
	}
	var out strings.Builder
	if err := tmpl.ExecuteTemplate(&out, "task-comments", view{CSRF: "tok", Data: data}); err != nil {
		t.Fatalf("rendering: %v", err)
	}
	return out.String()
}

func TestOnlyTheAuthorIsOfferedTheCommentEditor(t *testing.T) {
	t.Parallel()
	const edit, del = `action="/tasks/infra-1/comments/edit"`, `action="/tasks/infra-1/comments/delete"`
	cases := []struct {
		name      string
		viewer    string
		moderate  bool
		edit, del bool
	}{
		{"the author", "ada", false, true, true},
		{"another member", "bob", false, false, false},
		{"a tenant admin", "bob", true, false, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			page := renderOwnedThread(t, tc.viewer, tc.moderate)
			if got := strings.Contains(page, edit); got != tc.edit {
				t.Errorf("edit form drawn = %v, want %v", got, tc.edit)
			}
			if got := strings.Contains(page, del); got != tc.del {
				t.Errorf("delete form drawn = %v, want %v", got, tc.del)
			}
			if got := strings.Contains(page, "comment-editopen"); got != (tc.edit || tc.del) {
				t.Errorf("editor button drawn = %v", got)
			}
		})
	}
}
