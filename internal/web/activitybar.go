// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"errors"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/query"
)

// activityBar is the Activity screen's filter bar: the expression box, the
// terms in force as pills, the quick presets, the time control and the Add
// filter menu. Every control in it is a link or a GET form over the one
// expression, so all of it works without scripting; assets/activityfilter.js
// only adds search and the keyboard to the menu.
type activityBar struct {
	Expr    string
	Pills   []activityPill
	Presets []activityPreset
	Time    activityTimeCtl
	Menu    []activityMenuSection
	// Canonical is the address the screen means, set when the request named
	// the filter in the old parameters.
	Canonical string
	// Error is why the expression could not be answered, and Terms the
	// expression split up with the term at fault marked.
	Error   string
	Terms   []activityErrTerm
	Suggest activitySuggest
}

// activityErrTerm is one word of an expression that could not be answered.
type activityErrTerm struct {
	Raw string
	Bad bool
}

// activityPill is one term in force, drawn as a pill: what it selects by,
// whether it includes or excludes, the value with its avatar or project
// colour, a link that flips it and a link that drops it.
type activityPill struct {
	Key       string
	KeyLabel  string
	Icon      string
	Raw       string
	Negated   bool
	Negatable bool
	// Value is the value as written; Say, when set, is the words to show
	// instead, translated, with SayArg filled in.
	Value      string
	Say        string
	SayArg     string
	Avatar     *avatarView
	Accent     *projectAccent
	ToggleHref string
	RemoveHref string
	Bad        bool
}

// activityPreset is one quick filter: a link that turns a set of terms on or
// off.
type activityPreset struct {
	Say    string
	SayArg string
	Icon   string
	Href   string
	On     bool
}

// activityTimeCtl is the time control: a button naming the window in force,
// the usual windows as links, and a From and To form in the reader's zone.
type activityTimeCtl struct {
	Say     string
	SayArg  string
	Active  bool
	Presets []activityPreset
	Clear   string
	Base    string
	From    string
	To      string
}

// activityMenuSection is one section of the Add filter menu.
type activityMenuSection struct {
	ID     string
	Label  string
	Icon   string
	Groups []activityMenuGroup
}

// activityMenuGroup is a run of options under an optional heading.
type activityMenuGroup struct {
	ID      string
	Label   string
	Literal bool
	Options []activityMenuOption
}

// activityMenuOption is one value the menu offers. Its link adds the term, or
// takes it out when it is already in force; ExcludeHref does the same for the
// negated term.
type activityMenuOption struct {
	Label       string
	Say         string
	Note        string
	Icon        string
	Avatar      *avatarView
	Accent      *projectAccent
	Term        string
	Href        string
	ExcludeHref string
	Selected    bool
	Excluded    bool
}

// activitySuggest is what the expression box completes from, the data
// filterbar.js reads.
type activitySuggest struct {
	Keys    []string         `json:"keys"`
	Actor   []string         `json:"actor"`
	Project []suggestProject `json:"project"`
	Kind    []string         `json:"kind"`
	Action  []string         `json:"action"`
	Via     []string         `json:"via"`
	Source  []string         `json:"source"`
	Token   []string         `json:"token"`
	Since   []string         `json:"since"`
	Until   []string         `json:"until"`
	Person  []string         `json:"person"`
}

// activityAges are the windows the time control and the box offer.
var activityAges = []struct{ Value, Say string }{
	{"1h", "Last hour"}, {"24h", "Last 24 hours"}, {"7d", "Last 7 days"}, {"30d", "Last 30 days"},
}

// activityPeopleOnly are the channels the People only preset leaves out:
// changes nobody made by hand.
var activityPeopleOnly = []string{"-via:system", "-via:sync", "-via:import"}

// activityKeyLabels name each key on a pill, and the icon it carries.
var activityKeyLabels = map[string][2]string{
	"actor":   {"Person", "users"},
	"project": {"Project", "projects"},
	"task":    {"Task", "tasks"},
	"kind":    {"Kind", "details"},
	"action":  {"Action", "pi-bolt"},
	"via":     {"Channel", "connect"},
	"source":  {"Surface", "connect"},
	"token":   {"Token", "tokens"},
	"since":   {"Since", "recent"},
	"until":   {"Until", "recent"},
	"":        {"Text", "search"},
}

// activityKindGroups sort the kinds of record into the menu's groups. A kind
// missing here falls into the last group, so a new one is still offered.
var activityKindGroups = []struct {
	Label string
	Types []string
}{
	{"Work", []string{"task", "comment", "artifact", "project", "workflow", "field_def", "field", "tag",
		"template", "filter", "view"}},
	{"People and access", []string{"user", "user_invite", "membership", "actor", "project_access", "session",
		"api_token", "ssh_key", "totp", "sso_identity", "sso_provider", "scim", "scim_group", "pairing"}},
	{"Settings and integrations", nil},
}

// activityMenuCap bounds the people and tokens the menu lists; the box
// completes the rest.
const activityMenuCap = 200

// activityVocab is what the bar names terms with: the facets of the reader's
// log, the projects they can see, and who they are.
type activityVocab struct {
	facets   *core.AuditFacets
	projects []core.Project
	me       *core.Actor
	style    output.TimeStyle
	now      time.Time
	// lookup names an actor the facets do not hold, by identifier.
	lookup func(id string) *core.Actor
}

// newActivityBar draws the bar for a filter. from is the project the reader
// came from, or empty.
func newActivityBar(q activityQuery, v activityVocab, from string) activityBar {
	b := activityBar{Expr: q.Filter, Time: v.timeCtl(q), Presets: v.presets(q, from), Menu: v.menu(q),
		Suggest: v.suggest()}
	if q.Legacy {
		b.Canonical = q.Href("")
	}
	for _, t := range q.terms() {
		b.Pills = append(b.Pills, v.pill(q, t))
	}
	return b
}

// fail records why the expression could not be answered, marking the term
// at fault.
func (b *activityBar) fail(err error, bad int) {
	b.Error = errorText(err)
	for i, t := range activityTerms(b.Expr) {
		b.Terms = append(b.Terms, activityErrTerm{Raw: t.Raw, Bad: i == bad})
		if i == bad && i < len(b.Pills) {
			b.Pills[i].Bad = true
		}
	}
}

// errorText is what a refusal says, without the kind prefix.
func errorText(err error) string {
	var e *core.Error
	if errors.As(err, &e) {
		return e.Message
	}
	return err.Error()
}

// pill draws one term.
func (v activityVocab) pill(q activityQuery, t query.Term) activityPill {
	key := t.Key
	labels, known := activityKeyLabels[key]
	if !known {
		labels = [2]string{"", "filter"}
	}
	p := activityPill{Key: key, KeyLabel: labels[0], Icon: labels[1], Raw: t.Raw, Negated: t.Negated,
		Negatable: key != "since" && key != "until", Value: termValue(t)}
	if !known {
		p.Value = strings.TrimPrefix(t.Raw, query.NegationPrefix)
	}
	p.RemoveHref = q.without(func(o query.Term) bool { return o.Raw == t.Raw }).Href("")
	if p.Negatable {
		flipped := strings.TrimPrefix(t.Raw, query.NegationPrefix)
		if !t.Negated {
			flipped = query.NegationPrefix + flipped
		}
		p.ToggleHref = activityQuery{Filter: strings.Join(replaceWord(q.terms(), t.Raw, flipped), " ")}.Href("")
	}
	v.name(&p)
	return p
}

// replaceWord is the expression's words with one replaced.
func replaceWord(terms []query.Term, from, to string) []string {
	out := make([]string, len(terms))
	for i, t := range terms {
		out[i] = t.Raw
		if t.Raw == from {
			out[i] = to
		}
	}
	return out
}

// name fills in the words, picture and colour a pill shows for its value.
func (v activityVocab) name(p *activityPill) {
	switch p.Key {
	case "actor":
		if strings.EqualFold(p.Value, "me") {
			p.Say = "Me"
			if v.me != nil {
				av := besideName(newAvatar(v.me.ID, v.me.AvatarImage, v.me.Handle, "avatar"))
				p.Avatar = &av
			}
			return
		}
		if a, ok := v.actor(p.Value); ok {
			p.Value = a.Name
			av := besideName(newAvatar(a.ID, avatarDigest(a.AvatarURL), a.Name, "avatar"))
			p.Avatar = &av
		}
	case "project":
		if pr, ok := v.project(p.Value); ok {
			accent := projectAccents([]core.Project{pr})[pr.ID]
			p.Value, p.Accent = pr.Name, &accent
		}
	case "task":
		p.Value = output.ShowRef(p.Value)
	case "kind":
		if k, ok := core.AuditKindOf(strings.ToLower(p.Value)); ok {
			p.Say = k.Label
		}
	case "action":
		if !strings.HasSuffix(p.Value, "*") {
			p.Say = core.AuditActionLabel(strings.ToLower(p.Value))
		}
	case "via":
		if l, ok := viaChoiceLabels[core.ViaKind(strings.ToLower(p.Value))]; ok {
			p.Say, p.Icon = l, viaIcons[core.ViaKind(strings.ToLower(p.Value))]
		}
	case "source":
		p.Say = core.Source(strings.ToLower(p.Value)).Label()
	case "since", "until":
		p.Say, p.SayArg, p.Value = v.timeWords(p.Value)
	}
}

// timeWords names a since or until value: a usual age by its words, another
// age as "last 3d", and an instant in the reader's zone.
func (v activityVocab) timeWords(value string) (say, arg, literal string) {
	for _, a := range activityAges {
		if value == a.Value {
			return a.Say, "", value
		}
	}
	if t, err := query.ActivityTime(value, v.now, false); err == nil {
		if _, perr := time.Parse(time.RFC3339, value); perr == nil || strings.Contains(value, "-") {
			return "", "", v.style.Absolute(t)
		}
		return "Last %s", value, value
	}
	return "", "", value
}

// actor finds an actor the facets list by identifier or handle, or looks one
// up by identifier.
func (v activityVocab) actor(value string) (core.AuditActor, bool) {
	value = strings.TrimPrefix(value, "@")
	if v.facets != nil {
		for _, a := range v.facets.Actors {
			if a.ID == value || a.Handle != "" && strings.EqualFold(a.Handle, value) {
				return a, true
			}
		}
	}
	if v.lookup != nil {
		if a := v.lookup(value); a != nil {
			name := a.Handle
			if name == "" {
				name = core.FriendlyName(a.ID)
			}
			return core.AuditActor{ID: a.ID, Name: name, Handle: a.Handle, Kind: a.Kind,
				AvatarURL: avatarQuery(a.AvatarImage)}, true
		}
	}
	return core.AuditActor{}, false
}

// avatarQuery is a picture digest written the way the facets carry it, so
// avatarDigest reads both alike.
func avatarQuery(digest string) string {
	if digest == "" {
		return ""
	}
	return "?" + url.Values{"v": {digest}}.Encode()
}

// avatarDigest reads the picture digest out of an avatar address.
func avatarDigest(href string) string {
	_, q, ok := strings.Cut(href, "?")
	if !ok {
		return ""
	}
	values, err := url.ParseQuery(q)
	if err != nil {
		return ""
	}
	return values.Get("v")
}

// project finds a project by key or identifier.
func (v activityVocab) project(value string) (core.Project, bool) {
	for _, p := range v.projects {
		if strings.EqualFold(p.Key, value) || p.ID == value {
			return p, true
		}
	}
	return core.Project{}, false
}

// startOfDay is midnight of t's day in loc.
func startOfDay(t time.Time, loc *time.Location) time.Time {
	l := t.In(loc)
	return time.Date(l.Year(), l.Month(), l.Day(), 0, 0, 0, 0, loc)
}

// startOfWeek is the Monday midnight of t's week in loc.
func startOfWeek(t time.Time, loc *time.Location) time.Time {
	day := startOfDay(t, loc)
	return day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
}

// presets draws the quick filters: Mine, People only, Today, This week, and
// the project the reader arrived from.
func (v activityVocab) presets(q activityQuery, from string) []activityPreset {
	loc := v.style.Location()
	out := []activityPreset{toggle(q, "Mine", "", "users", "actor:me")}
	people := activityPreset{Say: "People only", Icon: "users", On: true}
	for _, t := range activityPeopleOnly {
		people.On = people.On && q.has(t)
	}
	next := q
	for _, t := range activityPeopleOnly {
		if people.On {
			next = next.toggled(t)
		} else if !next.has(t) {
			next = next.with(t)
		}
	}
	people.Href = next.Href("")
	out = append(out, people)
	out = append(out,
		toggle(q, "Today", "", "calendar", "since:"+startOfDay(v.now, loc).Format(time.RFC3339)),
		toggle(q, "This week", "", "calendar", "since:"+startOfWeek(v.now, loc).Format(time.RFC3339)))
	if p, ok := v.project(from); ok && from != "" {
		out = append(out, toggle(q, "Project %s", p.Name, "projects", query.Quote("project", p.Key)))
	}
	return out
}

// toggle is a preset that turns one term on or off.
func toggle(q activityQuery, say, arg, icon, term string) activityPreset {
	return activityPreset{Say: say, SayArg: arg, Icon: icon, On: q.has(term), Href: q.toggled(term).Href("")}
}

// timeCtl draws the time control for the window in force.
func (v activityVocab) timeCtl(q activityQuery) activityTimeCtl {
	loc := v.style.Location()
	untimed := q.without(func(t query.Term) bool { return t.Key == "since" || t.Key == "until" })
	c := activityTimeCtl{Say: "Any time", Clear: untimed.Href(""), Base: untimed.Filter}
	var since, until string
	for _, t := range q.terms() {
		switch t.Key {
		case "since":
			since = t.Value
		case "until":
			until = t.Value
		}
	}
	for _, a := range activityAges {
		c.Presets = append(c.Presets, activityPreset{Say: a.Say, Icon: "recent",
			Href: untimed.with("since:" + a.Value).Href(""), On: since == a.Value && until == ""})
	}
	c.Active = since != "" || until != ""
	switch {
	case since != "" && until != "":
		c.Say = "Custom range"
	case since != "":
		say, arg, literal := v.timeWords(since)
		switch {
		case say != "" && arg == "":
			c.Say = say
		case say != "":
			c.Say, c.SayArg = say, arg
		default:
			c.Say, c.SayArg = "Since %s", literal
		}
	case until != "":
		_, _, literal := v.timeWords(until)
		c.Say, c.SayArg = "Until %s", literal
	}
	if t, err := query.ActivityTime(since, v.now, false); since != "" && err == nil {
		c.From = t.In(loc).Format(SnoozeAtLayout)
	}
	if t, err := query.ActivityTime(until, v.now, true); until != "" && err == nil {
		c.To = t.In(loc).Format(SnoozeAtLayout)
	}
	return c
}

// menu draws the Add filter menu.
func (v activityVocab) menu(q activityQuery) []activityMenuSection {
	return []activityMenuSection{v.peopleSection(q), v.projectSection(q), v.kindSection(q), v.actionSection(q),
		v.channelSection(q), v.tokenSection(q)}
}

// option is one menu option for a term.
func option(q activityQuery, term string) activityMenuOption {
	o := activityMenuOption{Term: term, Selected: q.has(term), Excluded: q.has(query.NegationPrefix + term)}
	o.Href = q.toggled(term).Href("")
	o.ExcludeHref = q.toggled(query.NegationPrefix + term).Href("")
	return o
}

func (v activityVocab) peopleSection(q activityQuery) activityMenuSection {
	me := option(q, "actor:me")
	me.Say, me.Icon = "Me", "users"
	if v.me != nil {
		av := besideName(newAvatar(v.me.ID, v.me.AvatarImage, v.me.Handle, "avatar"))
		me.Avatar, me.Icon = &av, ""
		me.Note = "@" + v.me.Handle
	}
	g := activityMenuGroup{ID: "person", Options: []activityMenuOption{me}}
	if v.facets != nil {
		for _, a := range v.facets.Actors {
			if len(g.Options) > activityMenuCap {
				break
			}
			if v.me != nil && a.ID == v.me.ID {
				continue
			}
			o := option(q, actorTerm(a.ID, a.Handle))
			if !o.Selected && !o.Excluded && a.Handle != "" {
				if q.has("actor:"+a.ID) || q.has("-actor:"+a.ID) {
					o = option(q, "actor:"+a.ID)
				}
			}
			av := besideName(newAvatar(a.ID, avatarDigest(a.AvatarURL), a.Name, "avatar"))
			o.Label, o.Avatar = a.Name, &av
			if a.Handle != "" && a.Handle != a.Name {
				o.Note = "@" + a.Handle
			}
			g.Options = append(g.Options, o)
		}
	}
	return activityMenuSection{ID: "person", Label: "Person", Icon: "users", Groups: []activityMenuGroup{g}}
}

func (v activityVocab) projectSection(q activityQuery) activityMenuSection {
	g := activityMenuGroup{ID: "project"}
	accents := projectAccents(v.projects)
	for _, p := range v.projects {
		o := option(q, query.Quote("project", p.Key))
		accent := accents[p.ID]
		o.Label, o.Note, o.Accent = p.Name, output.ShowKey(p.Key), &accent
		g.Options = append(g.Options, o)
	}
	return activityMenuSection{ID: "project", Label: "Project", Icon: "projects", Groups: []activityMenuGroup{g}}
}

func (v activityVocab) kindSection(q activityQuery) activityMenuSection {
	groups := make([]activityMenuGroup, len(activityKindGroups))
	for i, kg := range activityKindGroups {
		groups[i] = activityMenuGroup{ID: "kind-" + slug(kg.Label), Label: kg.Label}
	}
	for _, k := range core.AuditKinds() {
		at := len(groups) - 1
		for i, kg := range activityKindGroups {
			if slices.Contains(kg.Types, k.Type) {
				at = i
			}
		}
		o := option(q, "kind:"+k.Type)
		o.Say, o.Note = k.Label, k.Type
		groups[at].Options = append(groups[at].Options, o)
	}
	return activityMenuSection{ID: "kind", Label: "Kind", Icon: "details", Groups: groups}
}

func (v activityVocab) actionSection(q activityQuery) activityMenuSection {
	var groups []activityMenuGroup
	at := map[string]int{}
	for _, a := range core.AuditActions() {
		kind := a.Kinds[0]
		i, ok := at[kind]
		if !ok {
			label := kind
			if k, found := core.AuditKindOf(kind); found {
				label = k.Label
			}
			i = len(groups)
			at[kind] = i
			groups = append(groups, activityMenuGroup{ID: "action-" + kind, Label: label})
		}
		o := option(q, "action:"+a.Value)
		o.Say, o.Note = a.Label, a.Value
		groups[i].Options = append(groups[i].Options, o)
	}
	return activityMenuSection{ID: "action", Label: "Action", Icon: "pi-bolt", Groups: groups}
}

func (v activityVocab) channelSection(q activityQuery) activityMenuSection {
	g := activityMenuGroup{ID: "channel"}
	for _, k := range core.ViaKinds {
		o := option(q, "via:"+string(k))
		o.Say, o.Icon, o.Note = viaChoiceLabels[k], viaIcons[k], string(k)
		g.Options = append(g.Options, o)
	}
	return activityMenuSection{ID: "channel", Label: "Channel", Icon: "connect", Groups: []activityMenuGroup{g}}
}

func (v activityVocab) tokenSection(q activityQuery) activityMenuSection {
	g := activityMenuGroup{ID: "token"}
	if v.facets != nil {
		for i, name := range v.facets.Tokens {
			if i >= activityMenuCap {
				break
			}
			o := option(q, query.Quote("token", name))
			o.Label, o.Icon = name, "tokens"
			g.Options = append(g.Options, o)
		}
	}
	return activityMenuSection{ID: "token", Label: "Token", Icon: "tokens", Groups: []activityMenuGroup{g}}
}

// suggest is the data the expression box completes from.
func (v activityVocab) suggest() activitySuggest {
	s := activitySuggest{
		Keys:   []string{"actor", "project", "task", "kind", "action", "via", "token", "since", "until", "source", "text"},
		Actor:  []string{"me"},
		Kind:   core.AuditKindTypes(),
		Source: []string{},
		Since:  []string{},
		Until:  []string{},
		Token:  []string{},
		Person: []string{},
	}
	for _, a := range activityAges {
		s.Since = append(s.Since, a.Value)
	}
	for _, src := range core.AuditSources {
		s.Source = append(s.Source, string(src))
	}
	for _, k := range core.ViaKinds {
		s.Via = append(s.Via, string(k))
	}
	for _, a := range core.AuditActions() {
		s.Action = append(s.Action, a.Value)
	}
	for _, p := range v.projects {
		s.Project = append(s.Project, suggestProject{Key: p.Key, Name: p.Name})
	}
	if v.facets != nil {
		for _, a := range v.facets.Actors {
			if a.Handle != "" {
				s.Actor = append(s.Actor, "@"+a.Handle)
			}
		}
		s.Token = append(s.Token, v.facets.Tokens...)
	}
	return s
}

// activityNarrowest is the term most likely to be the one emptying the feed,
// the one the no-match state offers to drop: the most specific key, the last
// written among equals.
func activityNarrowest(q activityQuery) (raw, href string) {
	rank := map[string]int{"task": 9, "token": 8, "action": 7, "": 6, "actor": 5, "project": 4, "kind": 3,
		"until": 2, "since": 2, "via": 1, "source": 1}
	best := -1
	terms := q.terms()
	for i, t := range terms {
		if best < 0 || rank[t.Key] >= rank[terms[best].Key] {
			best = i
		}
	}
	if best < 0 {
		return "", ""
	}
	drop := terms[best].Raw
	return drop, q.without(func(t query.Term) bool { return t.Raw == drop }).Href("")
}
