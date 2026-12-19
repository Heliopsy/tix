// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// The feed's sentences, badges and filter words follow the reader's language.
func TestActivityReadsInTheReadersLanguage(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	starred := b.createTask("infra", "starred in Bulgarian")
	b.createTask("infra", "created in Bulgarian")
	resp := b.post("/tasks/"+starred+"/star", url.Values{})
	_ = resp.Body.Close()

	b.lang = "bg-BG,bg;q=0.9"
	rows := activityRows(t, b.page("/activity"))
	if !strings.Contains(rows, `</a> създаде <a href="/tasks/`) {
		t.Errorf("a create does not read in Bulgarian:\n%s", rows)
	}
	if strings.Contains(rows, " created ") {
		t.Errorf("an English verb is left in the Bulgarian feed:\n%s", rows)
	}
	if !strings.Contains(rows, `<span class="badge actrow-action">Задача: звезда</span>`) {
		t.Errorf("the star's badge is not in Bulgarian:\n%s", rows)
	}

	bar := b.page("/activity?" + url.Values{"filter": {"action:task.star"}}.Encode())
	if pills := between(t, bar, `<ul class="afpills"`, "</ul>"); !strings.Contains(pills, `<span class="afpill-text">Задача: звезда</span>`) {
		t.Errorf("the action pill is not in Bulgarian:\n%s", pills)
	}
	if menu := between(t, bar, `id="af-action"`, "</section>"); !strings.Contains(menu, `<span class="afopt-label">Задача: създаване</span>`) {
		t.Errorf("the action menu is not in Bulgarian:\n%s", menu)
	}
}

// A picture drawn beside the name it shows carries no text of its own, so a
// screen reader says the name once.
func TestActivityPicturesBesideANameAreDecorative(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	b.createTask("infra", "pictured in the feed")
	actor, err := f.svc.SetActorAvatar(core.WithActor(context.Background(), &f.actorA), "", core.AvatarFile{Data: greenPNG(t)})
	if err != nil {
		t.Fatal(err)
	}
	img := `<img class="avatar avatar-pic" src="/actors/` + f.actorA.ID + `/avatar?v=` + actor.AvatarImage + `" alt="" aria-hidden="true"`

	page := b.page("/activity?" + url.Values{"filter": {"actor:@alice"}}.Encode())
	if row := between(t, activityRows(t, page), `<li class="actrow`, "</li>"); !strings.Contains(row, img) {
		t.Errorf("a row's picture is not decorative:\n%s", row)
	}
	if pills := between(t, page, `<ul class="afpills"`, "</ul>"); !strings.Contains(pills, img) {
		t.Errorf("the actor pill's picture is not decorative:\n%s", pills)
	}
}
