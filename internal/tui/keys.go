// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"fmt"

	"charm.land/bubbles/v2/key"
)

// KeyMap holds every binding the interface offers.
type KeyMap struct {
	Up            key.Binding
	Down          key.Binding
	Left          key.Binding
	Right         key.Binding
	Top           key.Binding
	Bottom        key.Binding
	Enter         key.Binding
	Back          key.Binding
	Filter        key.Binding
	ClearFltr     key.Binding
	Claim         key.Binding
	Release       key.Binding
	Transition    key.Binding
	New           key.Binding
	NewProject    key.Binding
	Edit          key.Binding
	Priority      key.Binding
	CyclePriority key.Binding
	Assign        key.Binding
	Comment       key.Binding
	Tag           key.Binding
	Untag         key.Binding
	Tags          key.Binding
	Depend        key.Binding
	Undepend      key.Binding
	CommentEdit   key.Binding
	React         key.Binding
	Delete        key.Binding
	Restore       key.Binding
	Star          key.Binding
	Check         key.Binding
	Snooze        key.Binding
	Level         key.Binding
	HideColumn    key.Binding
	StarColumn    key.Binding
	FoldColumn    key.Binding
	ColumnLeft    key.Binding
	ColumnRight   key.Binding
	ShowColumns   key.Binding
	NextPage      key.Binding
	PrevPage      key.Binding
	SavedFilters  key.Binding
	SaveFilter    key.Binding
	Copy          key.Binding
	Move          key.Binding
	Share         key.Binding
	CopyEntry     key.Binding
	Templates     key.Binding
	SaveTemplate  key.Binding
	Artifact      key.Binding
	ClaimNext     key.Binding
	Renew         key.Binding
	Reclaim       key.Binding
	Projects      key.Binding
	Project       key.Binding
	Fields        key.Binding
	Settings      key.Binding
	Activity      key.Binding
	Menu          key.Binding
	Pause         key.Binding
	History       key.Binding
	Inbox         key.Binding
	Transfer      key.Binding
	ToggleRead    key.Binding
	ReadAll       key.Binding
	Stats         key.Binding
	Tenant        key.Binding
	Integrations  key.Binding
	People        key.Binding
	Server        key.Binding
	Global        key.Binding
	Account       key.Binding
	Refresh       key.Binding
	Palette       key.Binding
	Help          key.Binding
	Quit          key.Binding
	Interrupt     key.Binding
	Accept        key.Binding
	Commit        key.Binding
	Cancel        key.Binding
	Agree         key.Binding
	NextField     key.Binding
	PrevField     key.Binding
}

// DefaultKeyMap returns the shipped bindings.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		Up:         key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:       key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Left:       key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "column left")),
		Right:      key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→/l", "column right")),
		Top:        key.NewBinding(key.WithKeys("g", "home"), key.WithHelp("g", "first")),
		Bottom:     key.NewBinding(key.WithKeys("G", "end"), key.WithHelp("G", "last")),
		Enter:      key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "open")),
		Back:       key.NewBinding(key.WithKeys("esc", "backspace"), key.WithHelp("esc", "back")),
		Filter:     key.NewBinding(key.WithKeys("/"), key.WithHelp("/", "filter")),
		ClearFltr:  key.NewBinding(key.WithKeys("C"), key.WithHelp("C", "clear filter")),
		Claim:      key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "claim")),
		Release:    key.NewBinding(key.WithKeys("x"), key.WithHelp("x", "release")),
		Transition: key.NewBinding(key.WithKeys("t"), key.WithHelp("t", "transition")),
		New:        key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new task")),
		NewProject: key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "new project")),
		// One edit key, not one per field. The form it opens already holds the
		// title, so a second binding for the title alone was a slower way to
		// do part of what this does.
		Edit:     key.NewBinding(key.WithKeys("e"), key.WithHelp("e", "edit task")),
		Priority: key.NewBinding(key.WithKeys("P"), key.WithHelp("P", "set priority")),
		// p steps one place down the scale and wraps at the bottom, so every
		// priority is reachable without leaving the board. P still picks one
		// outright, which is the shorter trip when the reader knows where they
		// are going.
		CyclePriority: key.NewBinding(key.WithKeys("p"), key.WithHelp("p", "cycle priority")),
		Assign:        key.NewBinding(key.WithKeys("A"), key.WithHelp("A", "set assignee")),
		Comment:       key.NewBinding(key.WithKeys("m"), key.WithHelp("m", "comment")),
		Tag:           key.NewBinding(key.WithKeys("#"), key.WithHelp("#", "add tag")),
		Untag:         key.NewBinding(key.WithKeys("U"), key.WithHelp("U", "remove tag")),
		// # and U take a name the reader already knows. L shows the names the
		// tenant has, which is what a reader who does not know them needs.
		Tags:        key.NewBinding(key.WithKeys("L"), key.WithHelp("L", "pick a tag")),
		Depend:      key.NewBinding(key.WithKeys("D"), key.WithHelp("D", "add dependency")),
		Undepend:    key.NewBinding(key.WithKeys("-"), key.WithHelp("-", "remove dependency")),
		CommentEdit: key.NewBinding(key.WithKeys("M"), key.WithHelp("M", "edit comment")),
		// & adds an emoji to the selected comment, or takes back one already
		// left. Every letter near m was taken.
		React:  key.NewBinding(key.WithKeys("&"), key.WithHelp("&", "react to comment")),
		Delete: key.NewBinding(key.WithKeys("X"), key.WithHelp("X", "delete")),
		// u, for undoing the deletion. It is the one key on a deleted card, and
		// vim's own undo, which is the reflex a reader arrives with.
		Restore: key.NewBinding(key.WithKeys("u"), key.WithHelp("u", "restore")),
		// *, the glyph the card marks a starred task with. It is the one
		// toggle on the board: pressed again it takes the star off.
		Star: key.NewBinding(key.WithKeys("*"), key.WithHelp("*", "star")),
		// [, the bracket a checklist item is written with. It asks for the
		// item's number and flips it: an open item is ticked, a ticked one
		// cleared.
		Check: key.NewBinding(key.WithKeys("["), key.WithHelp("[", "tick checklist item")),
		// b, for back later: s and z were spoken for. On a snoozed card the
		// same key unsnoozes, the way * takes a star off.
		Snooze: key.NewBinding(key.WithKeys("b"), key.WithHelp("b", "snooze")),
		Level:  key.NewBinding(key.WithKeys("i"), key.WithHelp("i", "set access level")),
		// The column keys. z folds, as it folds a region in vim, and Z, its
		// capital, puts the column away altogether. + stars it, beside * which
		// stars a task; < and > move it the way the arrows point; = shows
		// every column again.
		HideColumn:  key.NewBinding(key.WithKeys("Z"), key.WithHelp("Z", "hide column")),
		StarColumn:  key.NewBinding(key.WithKeys("+"), key.WithHelp("+", "star column")),
		FoldColumn:  key.NewBinding(key.WithKeys("z"), key.WithHelp("z", "collapse column")),
		ColumnLeft:  key.NewBinding(key.WithKeys("<"), key.WithHelp("<", "move column left")),
		ColumnRight: key.NewBinding(key.WithKeys(">"), key.WithHelp(">", "move column right")),
		ShowColumns: key.NewBinding(key.WithKeys("="), key.WithHelp("=", "show hidden columns")),
		// The page keys, which nothing else was on. One read of the board is
		// core.MaxPageLimit tasks, so these only matter on a project past that.
		NextPage: key.NewBinding(key.WithKeys("pgdown"), key.WithHelp("pgdown", "next page of tasks")),
		PrevPage: key.NewBinding(key.WithKeys("pgup"), key.WithHelp("pgup", "previous page of tasks")),
		// s, for saved, which nothing on the board was on; K keeps the filter
		// the board is showing under a name.
		SavedFilters: key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "saved filters")),
		SaveFilter:   key.NewBinding(key.WithKeys("K"), key.WithHelp("K", "save the filter")),
		// Y, vim's yank, which is the copy a reader of these schemes already
		// knows. Lowercase y is Agree, the answer to a confirmation.
		Copy: key.NewBinding(key.WithKeys("Y"), key.WithHelp("Y", "copy task")),
		// d, for dispatch: m and M are the comment keys and t moves a task
		// along its workflow. It only opens a project picker, so a reader
		// arriving with vim's dd deletes nothing.
		Move: key.NewBinding(key.WithKeys("d"), key.WithHelp("d", "move to project")),
		// ^, the arrow a share glyph draws. Every letter worth having is
		// spoken for, and Y already copies the task itself, not its link.
		Share: key.NewBinding(key.WithKeys("^"), key.WithHelp("^", "share task")),
		// ^ again on the activity view, where no task is selected to share:
		// the copy there is the selected event itself, as JSON.
		CopyEntry: key.NewBinding(key.WithKeys("^"), key.WithHelp("^", "copy as JSON")),
		// B, for a blueprint, since t, T and the obvious capitals are spoken
		// for. E keeps the selected task as an exemplar to make more from; K
		// went to saving the filter.
		Templates:    key.NewBinding(key.WithKeys("B"), key.WithHelp("B", "templates")),
		SaveTemplate: key.NewBinding(key.WithKeys("E"), key.WithHelp("E", "save as template")),
		// O, for the output a worker records. Lowercase o opens a new task under
		// vim and helix, so the capital is what the other taken letters use.
		Artifact:  key.NewBinding(key.WithKeys("O"), key.WithHelp("O", "record artifact")),
		ClaimNext: key.NewBinding(key.WithKeys("N"), key.WithHelp("N", "claim next")),
		Renew:     key.NewBinding(key.WithKeys("R"), key.WithHelp("R", "renew lease")),
		// F, for force. It is the one key offered over a task somebody else
		// holds, where c, x and R all have nothing to act on.
		Reclaim: key.NewBinding(key.WithKeys("F"), key.WithHelp("F", "reclaim lease")),
		// W, not p: p cycles the selected task's priority, and P is the picker
		// that sets one outright, so the project list takes the capital of the
		// project screen's own key rather than a third letter unrelated to
		// either.
		Projects: key.NewBinding(key.WithKeys("W"), key.WithHelp("W", "projects")),
		// w, for the workflow, which is the largest thing the screen shows. The
		// obvious letters are spoken for: p lists projects and , opens the
		// session's own preferences, which are a different kind of setting.
		Project:  key.NewBinding(key.WithKeys("w"), key.WithHelp("w", "project setup")),
		Fields:   key.NewBinding(key.WithKeys("f"), key.WithHelp("f", "custom fields")),
		Settings: key.NewBinding(key.WithKeys(","), key.WithHelp(",", "settings")),
		Activity: key.NewBinding(key.WithKeys("v"), key.WithHelp("v", "activity")),
		// ~, for home: every letter worth having is spoken for, and the start
		// menu is the one place every session can go back to.
		Menu: key.NewBinding(key.WithKeys("~"), key.WithHelp("~", "start menu")),
		// Space, the activity view's own key: it acts on no task there.
		Pause: key.NewBinding(key.WithKeys("space"), key.WithHelp("space", "pause/resume")),
		// H, for the stored history, beside v for the live tail. Lowercase h
		// moves a column, so the capital is what the taken letters already use.
		History: key.NewBinding(key.WithKeys("H"), key.WithHelp("H", "history")),
		// I, for the inbox. Lowercase i is free but the cross-view keys that
		// open a screen are capitals when they are not the obvious letter.
		Inbox: key.NewBinding(key.WithKeys("I"), key.WithHelp("I", "inbox")),
		// V, because every letter a transfer could be named by is spoken for:
		// t and T, x and X, e and E, o and O, and i is vim's and helix's edit.
		// J went to integrations.
		Transfer: key.NewBinding(key.WithKeys("V"), key.WithHelp("V", "import and export")),
		// Space toggles the selected item and a marks everything read: the
		// inbox's own keys, free there because the inbox acts on no task.
		ToggleRead: key.NewBinding(key.WithKeys("space"), key.WithHelp("space", "read/unread")),
		ReadAll:    key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "mark all read")),
		// S, not s: lowercase s is taken on the board, and a capital is what
		// the other cross-view keys already use when their letter is spoken
		// for.
		Stats:  key.NewBinding(key.WithKeys("S"), key.WithHelp("S", "statistics")),
		Tenant: key.NewBinding(key.WithKeys("T"), key.WithHelp("T", "tenant")),
		// @, the mark the interface already puts in front of a handle: every
		// capital worth having is spoken for.
		People: key.NewBinding(key.WithKeys("@"), key.WithHelp("@", "people")),
		// J, for the jobs that run outside the board: deliveries, imports and
		// pruning. Every capital nearer the meaning was spoken for.
		Integrations: key.NewBinding(key.WithKeys("J"), key.WithHelp("J", "integrations")),
		// % and !, because every letter worth having is spoken for. % reads the
		// server's load and connections; ! is the one that acts across tenants.
		Server: key.NewBinding(key.WithKeys("%"), key.WithHelp("%", "server")),
		Global: key.NewBinding(key.WithKeys("!"), key.WithHelp("!", "global admin")),
		// $, the shell's prompt for an ordinary user, for the screen about
		// you: @ is people and every letter worth having is spoken for.
		Account: key.NewBinding(key.WithKeys("$"), key.WithHelp("$", "account")),
		Refresh: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "refresh")),
		// ctrl+k and :, the two keys nothing else was on. Not g: Top is bound
		// to it, and gg-style motion is muscle memory for exactly the readers
		// who would reach for a list of actions.
		Palette:   key.NewBinding(key.WithKeys("ctrl+k", ":"), key.WithHelp("ctrl+k", "commands")),
		Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "help")),
		Quit:      key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
		Interrupt: key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "interrupt")),
		Accept:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "apply")),
		// A second way to apply, for the fields enter cannot end. Inside a
		// multi-line field enter is a newline, which is the whole point of the
		// field, so the form needs a key that never means anything else.
		Commit: key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "apply")),
		Cancel: key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
		// Not enter. A confirmation answered by the key every other input is
		// accepted with is answered by reflex, which is the habit a destructive
		// confirmation exists to interrupt.
		Agree: key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "confirm")),
		// tab and shift+tab, taken off column movement. A form holding a text
		// field cannot spend the arrows on moving between fields, because the
		// field the reader is typing in needs them.
		NextField: key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab", "next field")),
		PrevField: key.NewBinding(key.WithKeys("shift+tab"), key.WithHelp("shift+tab", "previous field")),
	}
}

// HelpEntry is one line of the help view.
type HelpEntry struct {
	Keys string
	Desc string
}

// entry renders a binding as a help line.
func entry(b key.Binding) HelpEntry {
	return HelpEntry{Keys: b.Help().Key, Desc: b.Help().Desc}
}

// actionID names one action the interface performs. The name exists so that the
// binding, the human name and the behaviour can sit in three places that a
// compiler holds together: the action's row in the table below, its case in
// Model.performAction, and nothing else.
type actionID int

// The actions. Cross-view first, then the ones that act on the selected task,
// in the order the help overlay lists them.
const (
	doPalette actionID = iota
	doHelp
	doRefresh
	doMenu
	doProjects
	doProject
	doSettings
	doActivity
	doHistory
	doInbox
	doStats
	doTenant
	doIntegrations
	doPeople
	doServer
	doGlobal
	doAccount
	doTransfer
	doQuit
	doInterrupt

	doNewTask
	doClaimNext
	doClaim
	doRelease
	doTransition
	doEdit
	doPriority
	doCyclePriority
	doAssign
	doComment
	doCommentEdit
	doReact
	doTag
	doUntag
	doTags
	doDepend
	doUndepend
	doDelete
	doRestore
	doStar
	doCheck
	doSnooze
	doLevel
	doCopy
	doMove
	doShare
	doTemplates
	doSaveTemplate
	doArtifact
	doRenew
	doReclaim

	doHideColumn
	doStarColumn
	doFoldColumn
	doColumnLeft
	doColumnRight
	doShowColumns

	doSavedFilters
	doSaveFilter

	doNextPage
	doPrevPage
)

// Action is one thing the interface can be asked to do: what performs it, what
// presses it, and what it needs before it may be offered. Its human name is the
// binding's own help text, so no second name can drift from the one the footer
// prints.
//
// It is the one list. The help overlay renders from it, the palette renders from
// it, and a key press resolves through it into the single switch that performs
// it, so none of the three can offer an action another does not have.
type Action struct {
	id      actionID
	binding key.Binding
	// opens is the view this action enters, and always marks an action that
	// needs no authority at all, such as refresh.
	opens  viewKind
	always bool
	// gate is the registry operations this action's authority is asked of.
	gate gatedAction
	// needsTask and needsProject are the context an action cannot run without,
	// so an entry offered with nothing selected is never a refusal waiting to
	// happen.
	needsTask    bool
	needsProject bool
	// needsColumn and needsHidden are the board's own context: a column the
	// arrangement can name under the selection, a neighbour to move it past,
	// and hidden columns to show.
	needsColumn bool
	needsLeft   bool
	needsRight  bool
	needsHidden bool
	// needsFilter is a filter on the board to keep.
	needsFilter bool
	// needsNextPage and needsPrevPage are a page of the board's tasks past or
	// before the one it holds.
	needsNextPage bool
	needsPrevPage bool
	// hidden keeps an action out of the palette while leaving it in the help
	// overlay. Only the palette's own key is hidden: an entry for the door the
	// reader is already standing in is a row that teaches nothing.
	hidden bool
}

// Name is what the action is called on screen.
func (a Action) Name() string { return a.binding.Help().Desc }

// Keys is the key the action is reached by, as the footer prints it.
func (a Action) Keys() string { return a.binding.Help().Key }

// opensView reports whether the only thing this action needs is that the reader
// be offered the view it enters. It is what separates the navigation keys from
// the ones that act on something, since both live in the same list.
func (a Action) opensView() bool {
	return !a.always && !a.hidden && !a.needsTask && !a.needsProject && !a.needsColumn && !a.needsHidden && !a.needsFilter &&
		!a.needsNextPage && !a.needsPrevPage &&
		len(a.gate.methods) == 0 && len(a.gate.needs) == 0
}

// globalKeys pairs each cross-view binding with the view it opens, so the help
// overlay and the key that opens the view cannot disagree about which views a
// reader has.
func (k KeyMap) globalKeys() []Action {
	return []Action{
		{id: doPalette, binding: k.Palette, always: true, hidden: true},
		{id: doHelp, binding: k.Help, always: true},
		{id: doRefresh, binding: k.Refresh, always: true},
		{id: doMenu, binding: k.Menu, opens: viewMenu},
		{id: doProjects, binding: k.Projects, opens: viewProjects},
		{id: doProject, binding: k.Project, opens: viewProject},
		{id: doSettings, binding: k.Settings, opens: viewSettings},
		{id: doActivity, binding: k.Activity, opens: viewActivity},
		{id: doHistory, binding: k.History, opens: viewHistory},
		{id: doStats, binding: k.Stats, opens: viewStats},
		{id: doTenant, binding: k.Tenant, opens: viewTenant},
		{id: doInbox, binding: k.Inbox, opens: viewInbox},
		{id: doIntegrations, binding: k.Integrations, opens: viewIntegrations},
		{id: doPeople, binding: k.People, opens: viewPeople},
		{id: doServer, binding: k.Server, opens: viewServer},
		{id: doGlobal, binding: k.Global, opens: viewGlobal},
		{id: doAccount, binding: k.Account, opens: viewAccount},
		{id: doTransfer, binding: k.Transfer, opens: viewTransfer},
		{id: doQuit, binding: k.Quit, always: true},
		{id: doInterrupt, binding: k.Interrupt, always: true},
	}
}

// Actions is every action the interface performs: the cross-view ones, then the
// ones that act on the selected task. The order is the order the help overlay
// already prints, which is what keeps the palette reading the same way down the
// page as the overlay a reader may have learnt it from.
func (k KeyMap) Actions() []Action {
	return append(append(append(append(k.globalKeys(), k.taskBindings()...), k.columnBindings()...),
		k.filterBindings()...), k.pageBindings()...)
}

// pageBindings read the board's next or previous page of tasks by number.
func (k KeyMap) pageBindings() []Action {
	return []Action{
		{id: doNextPage, binding: k.NextPage, needsProject: true, needsNextPage: true,
			gate: gatedAction{binding: k.NextPage, methods: []string{"ListTasks"}}},
		{id: doPrevPage, binding: k.PrevPage, needsProject: true, needsPrevPage: true,
			gate: gatedAction{binding: k.PrevPage, methods: []string{"ListTasks"}}},
	}
}

// pageHelp lists the page keys this reader's authority reaches.
func (k KeyMap) pageHelp(may func(string) bool) []HelpEntry {
	out := make([]HelpEntry, 0, 2)
	for _, a := range k.pageBindings() {
		if a.gate.permitted(may) {
			out = append(out, entry(a.binding))
		}
	}
	return out
}

// filterBindings are the board's saved filter actions: pick one to apply,
// and keep the filter in force under a name.
func (k KeyMap) filterBindings() []Action {
	return []Action{
		{id: doSavedFilters, binding: k.SavedFilters, needsProject: true,
			gate: gatedAction{binding: k.SavedFilters, methods: []string{"ListSavedFilters"}}},
		{id: doSaveFilter, binding: k.SaveFilter, needsProject: true, needsFilter: true,
			gate: gatedAction{binding: k.SaveFilter, methods: []string{"CreateSavedFilter"}}},
	}
}

// filterHelp lists the saved filter actions this reader's authority reaches.
func (k KeyMap) filterHelp(may func(string) bool) []HelpEntry {
	out := make([]HelpEntry, 0, 2)
	for _, a := range k.filterBindings() {
		if a.gate.permitted(may) {
			out = append(out, entry(a.binding))
		}
	}
	return out
}

// columnBindings are the actions on the board's selected column, each against
// the operation it calls. Reading the arrangement is needed too, because a
// board that cannot read it cannot draw what these change.
func (k KeyMap) columnBindings() []Action {
	set := gatedAction{methods: []string{"SetGroupPref"}, needs: []string{"ListGroupPrefs"}}
	order := gatedAction{methods: []string{"OrderGroups"}, needs: []string{"ListGroupPrefs"}}
	with := func(b key.Binding, g gatedAction) gatedAction { g.binding = b; return g }
	return []Action{
		{id: doHideColumn, binding: k.HideColumn, needsColumn: true, gate: with(k.HideColumn, set)},
		{id: doStarColumn, binding: k.StarColumn, needsColumn: true, gate: with(k.StarColumn, set)},
		{id: doFoldColumn, binding: k.FoldColumn, needsColumn: true, gate: with(k.FoldColumn, set)},
		{id: doColumnLeft, binding: k.ColumnLeft, needsColumn: true, needsLeft: true, gate: with(k.ColumnLeft, order)},
		{id: doColumnRight, binding: k.ColumnRight, needsColumn: true, needsRight: true, gate: with(k.ColumnRight, order)},
		{id: doShowColumns, binding: k.ShowColumns, needsHidden: true, gate: with(k.ShowColumns, set)},
	}
}

// columnHelp lists the column actions this reader's authority reaches.
func (k KeyMap) columnHelp(may func(string) bool) []HelpEntry {
	out := make([]HelpEntry, 0, len(k.columnBindings()))
	for _, a := range k.columnBindings() {
		if a.gate.permitted(may) {
			out = append(out, entry(a.binding))
		}
	}
	return out
}

// ResolveAction finds the action a key press performs. It is how the keystroke
// path reaches the same list the palette lists from, so a key cannot do
// something the palette does not offer, or offer something the key does not do.
func ResolveAction[K fmt.Stringer](pressed K, among []Action) (Action, bool) {
	for _, a := range among {
		if key.Matches(pressed, a.binding) {
			return a, true
		}
	}
	return Action{}, false
}

// GlobalHelp lists the bindings that work in every view, leaving out the ones
// that open a view this reader is not offered. A key documented in the overlay
// is a promise that pressing it does something, and the overlay used to render
// every binding regardless of who was reading it.
//
// A nil predicate offers none of the views, the same closed default the
// interface itself takes.
func (k KeyMap) GlobalHelp(offered func(viewKind) bool) []HelpEntry {
	out := make([]HelpEntry, 0, len(k.globalKeys()))
	for _, g := range k.globalKeys() {
		if !g.always && (offered == nil || !offered(g.opens)) {
			continue
		}
		out = append(out, entry(g.binding))
	}
	return out
}

// gatedAction pairs a binding with the registry operations whose authority it
// needs. A binding listed with several is offered when any one of them is
// permitted, which is what the delete key wants: it removes a task or a
// comment, and the two are separate authorities.
type gatedAction struct {
	binding key.Binding
	methods []string
	// needs are the operations the action cannot do without, on top of the one
	// it performs. The tag picker lists before it changes, so a reader who may
	// change tags and not read them is offered nothing rather than a picker
	// with nothing in it.
	needs []string
}

// permitted reports whether a reader may press this binding. A nil predicate
// permits nothing, the same closed default the rest of the interface takes, and
// a binding naming no operation is always offered.
func (g gatedAction) permitted(may func(string) bool) bool {
	if len(g.methods) == 0 && len(g.needs) == 0 {
		return true
	}
	if may == nil {
		return false
	}
	for _, method := range g.needs {
		if !may(method) {
			return false
		}
	}
	if len(g.methods) == 0 {
		return true
	}
	for _, method := range g.methods {
		if may(method) {
			return true
		}
	}
	return false
}

// taskBindings are the actions that act on the selected task, each against the
// operation it calls. One list, so the footer, the help overlay and the
// keystroke cannot disagree about who may press a key.
// Creating a task and claiming the next one are listed here because they are
// dispatched with the rest, but neither acts on the selection: one needs an open
// project and the other takes whatever the queue hands out.
func (k KeyMap) taskBindings() []Action {
	return []Action{
		{id: doNewTask, binding: k.New, needsProject: true,
			gate: gatedAction{methods: []string{"CreateTask"}}},
		{id: doClaimNext, binding: k.ClaimNext,
			gate: gatedAction{methods: []string{"ClaimNext"}}},
		{id: doClaim, binding: k.Claim, needsTask: true,
			gate: gatedAction{methods: []string{"ClaimTask"}}},
		{id: doRelease, binding: k.Release, needsTask: true,
			gate: gatedAction{methods: []string{"ReleaseLease"}}},
		{id: doTransition, binding: k.Transition, needsTask: true,
			gate: gatedAction{methods: []string{"TransitionTask"}}},
		{id: doEdit, binding: k.Edit, needsTask: true,
			gate: gatedAction{methods: []string{"UpdateTask"}}},
		{id: doPriority, binding: k.Priority, needsTask: true,
			gate: gatedAction{methods: []string{"UpdateTask"}}},
		{id: doCyclePriority, binding: k.CyclePriority, needsTask: true,
			gate: gatedAction{methods: []string{"UpdateTask"}}},
		{id: doAssign, binding: k.Assign, needsTask: true,
			gate: gatedAction{methods: []string{"UpdateTask"}, needs: []string{"ListActors"}}},
		{id: doComment, binding: k.Comment, needsTask: true,
			gate: gatedAction{methods: []string{"AddComment"}}},
		{id: doCommentEdit, binding: k.CommentEdit, needsTask: true,
			gate: gatedAction{methods: []string{"EditComment"}}},
		{id: doReact, binding: k.React, needsTask: true,
			gate: gatedAction{methods: []string{"AddReaction"}, needs: []string{"RemoveReaction"}}},
		{id: doTag, binding: k.Tag, needsTask: true,
			gate: gatedAction{methods: []string{"AddTag"}}},
		{id: doUntag, binding: k.Untag, needsTask: true,
			gate: gatedAction{methods: []string{"RemoveTag"}}},
		{id: doTags, binding: k.Tags, needsTask: true,
			gate: gatedAction{methods: []string{"AddTag", "RemoveTag"}, needs: []string{"ListTags"}}},
		{id: doDepend, binding: k.Depend, needsTask: true,
			gate: gatedAction{methods: []string{"AddDependency"}}},
		{id: doUndepend, binding: k.Undepend, needsTask: true,
			gate: gatedAction{methods: []string{"RemoveDependency"}}},
		{id: doDelete, binding: k.Delete, needsTask: true,
			gate: gatedAction{methods: []string{"DeleteTask", "DeleteComment"}}},
		{id: doRestore, binding: k.Restore, needsTask: true,
			gate: gatedAction{methods: []string{"RestoreTask"}}},
		{id: doSnooze, binding: k.Snooze, needsTask: true,
			gate: gatedAction{methods: []string{"SnoozeTask"}, needs: []string{"UnsnoozeTask"}}},
		{id: doLevel, binding: k.Level, needsTask: true,
			gate: gatedAction{methods: []string{"SetTaskLevel"}}},
		{id: doStar, binding: k.Star, needsTask: true,
			gate: gatedAction{methods: []string{"StarTask"}, needs: []string{"UnstarTask"}}},
		{id: doCheck, binding: k.Check, needsTask: true,
			gate: gatedAction{methods: []string{"CheckTaskItem"}}},
		{id: doCopy, binding: k.Copy, needsTask: true,
			gate: gatedAction{methods: []string{"CopyTask"}}},
		{id: doMove, binding: k.Move, needsTask: true,
			gate: gatedAction{methods: []string{"MoveTask"}}},
		{id: doShare, binding: k.Share, needsTask: true,
			gate: gatedAction{methods: []string{"GetTask"}}},
		{id: doTemplates, binding: k.Templates, needsProject: true,
			gate: gatedAction{methods: []string{"UseTemplate", "GetTemplate", "UpdateTemplate", "DeleteTemplate"},
				needs: []string{"ListTemplates"}}},
		{id: doSaveTemplate, binding: k.SaveTemplate, needsTask: true,
			gate: gatedAction{methods: []string{"SaveTemplate"}}},
		{id: doArtifact, binding: k.Artifact, needsTask: true,
			gate: gatedAction{methods: []string{"PutArtifact"}}},
		{id: doRenew, binding: k.Renew, needsTask: true,
			gate: gatedAction{methods: []string{"RenewLease"}}},
		{id: doReclaim, binding: k.Reclaim, needsTask: true,
			gate: gatedAction{methods: []string{"ForceReclaim"}}},
	}
}

// taskActions are the bindings that act on the selected task, offered wherever
// a task is selected so the board and the detail view stay in step, and only as
// far as this reader's authority reaches: a key documented for an operation the
// service will refuse tells the reader the refusal was their mistake.
func (k KeyMap) taskActions(may func(string) bool) []HelpEntry {
	out := make([]HelpEntry, 0, len(k.taskBindings()))
	for _, a := range k.taskBindings() {
		if a.gate.permitted(may) {
			out = append(out, entry(a.binding))
		}
	}
	return out
}

// ViewHelp lists the bindings of one view, as far as this reader's authority
// reaches. A nil predicate offers none of the gated actions.
func (k KeyMap) ViewHelp(v viewKind, may func(string) bool) []HelpEntry {
	switch v {
	case viewProjects:
		return append([]HelpEntry{
			entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom),
			entry(k.Enter), entry(k.NewProject),
		}, k.projectStarHelp(may)...)
	case viewBoard:
		return append([]HelpEntry{
			entry(k.Left), entry(k.Right), entry(k.Up), entry(k.Down), entry(k.Enter),
			entry(k.Filter), entry(k.ClearFltr),
		}, append(append(append(append(k.filterHelp(may), k.taskActions(may)...), k.columnHelp(may)...),
			k.pageHelp(may)...), entry(k.Back))...)
	case viewDetail:
		return append(append([]HelpEntry{entry(k.Up), entry(k.Down)}, k.commentHelp()...),
			append(k.taskActions(may), entry(k.Back))...)
	case viewSettings:
		return append([]HelpEntry{entry(k.Up), entry(k.Down)},
			append(k.settingHelp(), entry(k.Back))...)
	case viewActivity:
		return []HelpEntry{
			entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom),
			{Keys: "↑ at the top", Desc: "read the older entries of the log"},
			entry(k.Filter), {Keys: "tab", Desc: "complete a filter term while typing one"},
			{Keys: k.Enter.Help().Key, Desc: "show or fold the entries of a run"},
			entry(k.ClearFltr), entry(k.Pause), entry(k.CopyEntry), entry(k.Refresh), entry(k.Back),
		}
	case viewMenu:
		return []HelpEntry{
			entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom), entry(k.Enter),
			{Keys: "←/→", Desc: "pick a project to watch"},
		}
	case viewTenant:
		return append([]HelpEntry{
			entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom), entry(k.Enter),
		}, append(k.tenantActions(may), entry(k.Back))...)
	case viewHistory:
		return []HelpEntry{
			entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom), entry(k.Back),
		}
	case viewInbox:
		return []HelpEntry{
			entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom), entry(k.Enter),
			entry(k.ToggleRead), entry(k.ReadAll), entry(k.Back),
		}
	case viewPeople:
		return append([]HelpEntry{entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom)},
			append(k.peopleActions(may), entry(k.Back))...)
	case viewProject:
		return append([]HelpEntry{entry(k.Up), entry(k.Down)},
			append(k.projectActions(may), entry(k.Back))...)
	case viewIntegrations:
		return append([]HelpEntry{entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom)},
			append(k.integrationHelp(may), entry(k.Back))...)
	case viewServer:
		return append([]HelpEntry{entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom)},
			append(permittedEntries(k.serverBindings(), may), entry(k.Back))...)
	case viewGlobal:
		return append([]HelpEntry{entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom)},
			append(k.globalHelp(may), entry(k.Back))...)
	case viewAccount:
		return append(append([]HelpEntry{entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom)},
			k.accountActions(may)...), append(k.pickerHelp(), entry(k.Back))...)
	case viewTransfer:
		return k.transferHelp(false)
	default:
		return []HelpEntry{entry(k.Up), entry(k.Down), entry(k.Back)}
	}
}

// projectStarHelp is the projects view's star and starred filter. The filter
// reads stars the listing already carries, so it is always offered; the star
// only to a reader who may set one.
func (k KeyMap) projectStarHelp(may func(string) bool) []HelpEntry {
	out := []HelpEntry{{Keys: k.Filter.Help().Key, Desc: "starred only"}}
	star := gatedAction{binding: k.Star, methods: []string{"StarProject", "UnstarProject"}}
	if star.permitted(may) {
		out = append([]HelpEntry{{Keys: k.Star.Help().Key, Desc: "star project"}}, out...)
	}
	return out
}

// viewAction is one of a configuration screen's bindings: the key it borrows
// from the board, the authority it needs, and what it does here. The description
// is its own because "edit title" on a screen holding no task describes the
// board.
type viewAction struct {
	gatedAction
	desc string
}

// projectBindings are the actions the project screen offers, each against the
// operation it calls. One list, so the footer, the help overlay and the
// keystroke cannot disagree about who may press a key.
//
// The keys are the board's own, which is what keeps every scheme working here
// without rebinding anything: a reader who moved Edit onto i edits a
// project with i too.
func (k KeyMap) projectBindings() []viewAction {
	return []viewAction{
		{gatedAction{binding: k.Edit, methods: []string{"UpdateProject"}}, "edit project"},
		{gatedAction{binding: k.Delete,
			methods: []string{"ArchiveProject", "DeleteProject"}}, "archive or delete"},
		{gatedAction{binding: k.New, methods: []string{"PutFieldDef"}}, "new field"},
		{gatedAction{binding: k.Fields, methods: []string{"PutFieldDef", "DeleteFieldDef"},
			needs: []string{"ListFieldDefs"}}, "custom fields"},
		{gatedAction{binding: k.Assign, methods: []string{"PutProjectGrant"},
			needs: []string{"GetProjectAccess"}}, descGrant},
		{gatedAction{binding: k.Untag, methods: []string{"RemoveProjectGrant"},
			needs: []string{"GetProjectAccess"}}, descUngrant},
		{gatedAction{binding: k.HideColumn, methods: []string{"SetProjectRestricted"},
			needs: []string{"GetProjectAccess"}}, descRestrict},
	}
}

// entry renders a project action as a help line, under the description the
// project screen gives it.
func (a viewAction) entry() HelpEntry {
	return HelpEntry{Keys: a.binding.Help().Key, Desc: a.desc}
}

// projectActions are the project screen's bindings, as far as this reader's
// authority reaches.
func (k KeyMap) projectActions(may func(string) bool) []HelpEntry {
	out := make([]HelpEntry, 0, len(k.projectBindings()))
	for _, a := range k.projectBindings() {
		if a.permitted(may) {
			out = append(out, a.entry())
		}
	}
	return out
}

// tenantBindings are the actions the tenant screen offers, each against the
// operation it calls. One list, so the footer, the help overlay and the
// keystroke cannot disagree about who may press a key.
//
// The keys are the board's own, which is what keeps every scheme working here
// without rebinding anything: a reader who moved New onto o adds a domain with
// o too.
func (k KeyMap) tenantBindings() []viewAction {
	return []viewAction{
		{gatedAction{binding: k.Edit, methods: []string{"UpdateTenant"}}, "edit tenant"},
		{gatedAction{binding: k.New, methods: []string{"AddDomain", "AddMember"}}, "add domain or member"},
		{gatedAction{binding: k.Delete,
			methods: []string{"RemoveDomain", "RemoveMember"}}, "remove the selected row"},
	}
}

// tenantActions are the tenant screen's bindings, as far as this reader's
// authority reaches.
func (k KeyMap) tenantActions(may func(string) bool) []HelpEntry {
	out := make([]HelpEntry, 0, len(k.tenantBindings()))
	for _, a := range k.tenantBindings() {
		if a.permitted(may) {
			out = append(out, a.entry())
		}
	}
	return out
}

// tenantShort offers the tenant screen's keys, dropping the removal when the
// screen holds no domain and no member: a key that can only report having
// nothing to act on is a promise the footer should not make.
func (k KeyMap) tenantShort(ctx ActionContext) []HelpEntry {
	out := make([]HelpEntry, 0, len(k.tenantBindings()))
	for _, a := range k.tenantBindings() {
		if !a.permitted(ctx.May) {
			continue
		}
		if a.desc == "remove the selected row" && !ctx.HasRows {
			continue
		}
		out = append(out, a.entry())
	}
	return out
}

// commentHelp relabels the column keys for the detail view, where they step
// through the comment thread rather than between columns. The detail view has no
// columns, so the keys were idle there, and a thread whose entries cannot be
// selected is a thread whose entries cannot be edited or removed.
func (k KeyMap) commentHelp() []HelpEntry {
	return []HelpEntry{
		{Keys: k.Left.Help().Key, Desc: "previous comment"},
		{Keys: k.Right.Help().Key, Desc: "next comment"},
	}
}

// settingHelp relabels the column keys for the settings view, where they step
// through a setting's values rather than moving between columns. A footer that
// promised "column left" on a screen with no columns was describing the board.
func (k KeyMap) settingHelp() []HelpEntry {
	return []HelpEntry{
		{Keys: k.Left.Help().Key, Desc: "previous value"},
		{Keys: k.Right.Help().Key, Desc: "next value"},
	}
}

// ActionContext is what the footer needs to know about the selected task in
// order to decide which keys it may offer.
type ActionContext struct {
	HasProject    bool
	HasTask       bool
	HeldHere      bool
	HeldElsewhere bool
	CanTransition bool
	// HasComment reports whether the open task has a thread to step through,
	// so the detail view does not advertise a cursor over nothing.
	HasComment bool
	// HasFields reports whether the open project defines custom fields, so the
	// project screen does not advertise a picker with nothing to pick.
	HasFields bool
	// HasAccess reports that the project screen read the project's access, so
	// it offers the keys that change it; HasGrants that there is a grant to
	// remove.
	HasAccess bool
	HasGrants bool
	// HasRows reports whether the tenant screen holds a domain or a member, so
	// it does not advertise a removal with nothing under the cursor.
	HasRows bool
	// Mode names the part of a view with several that is open, such as the
	// global admin view's users of one tenant, and Row the kind of row under
	// the cursor there, so its footer offers the keys that part answers.
	Mode string
	Row  string
	// Picking and Enrolling report that the account screen has its scope
	// picker or a begun enrolment open, which take the keyboard from the
	// listing and answer to keys of their own.
	Picking   bool
	Enrolling bool
	// IsDeleted reports whether the selected card is one of the deleted tasks a
	// filter revealed. A deleted task accepts one action, so the footer offers
	// that one and none of the editing keys the service would refuse.
	IsDeleted bool
	// HasColumn reports a board column under the selection that the reader's
	// arrangement can name; CanLeft and CanRight that it has a neighbour of
	// its own kind to trade places with; HasHidden that columns are hidden.
	HasColumn bool
	CanLeft   bool
	CanRight  bool
	HasHidden bool
	// HasFilter reports a filter in force on the board, which is what saving
	// one needs.
	HasFilter bool
	// HasNextPage and HasPrevPage report a page of the board's tasks after or
	// before the one it holds.
	HasNextPage bool
	HasPrevPage bool
	// Integ describes the integrations view's open tab and the row under its
	// cursor.
	Integ IntegrationsContext
	// Hosted reports a session the client's files are not on, where the
	// transfer view names commands and starts nothing. HasPlan reports an
	// import preview on screen, and CanImport that it may be written.
	Hosted    bool
	HasPlan   bool
	CanImport bool
	// May reports whether this reader holds the authority one operation needs,
	// asked of the capability registry. Nil offers none of the gated actions.
	May func(string) bool
}

// ShortHelp lists the bindings a view advertises on its footer. A key in the
// footer is a promise that pressing it will work, so an action the selected
// task cannot accept is left out rather than offered and then refused. The
// help view still documents every binding the view has.
func (k KeyMap) ShortHelp(v viewKind, ctx ActionContext) []HelpEntry {
	var short []HelpEntry
	switch v {
	case viewProjects:
		short = append([]HelpEntry{entry(k.Up), entry(k.Down), entry(k.Enter), entry(k.NewProject)},
			k.projectStarHelp(ctx.May)...)
	case viewSettings:
		short = append([]HelpEntry{entry(k.Up), entry(k.Down)},
			append(k.settingHelp(), entry(k.Back))...)
	case viewBoard:
		short = []HelpEntry{entry(k.Enter)}
		if ctx.HasProject {
			short = append(short, k.offer(ctx, gatedAction{binding: k.New, methods: []string{"CreateTask"}})...)
		}
		short = append(short, k.claimHelp(ctx)...)
		short = append(short, k.editHelp(ctx)...)
		short = append(short, entry(k.Filter), entry(k.Back))
	case viewDetail:
		short = append(k.editHelp(ctx), k.claimHelp(ctx)...)
		if ctx.HasComment {
			short = append(short, k.commentHelp()...)
		}
		short = append(short, entry(k.Back))
	case viewActivity:
		short = []HelpEntry{entry(k.Up), entry(k.Down), entry(k.Filter), entry(k.Pause), entry(k.Back)}
	case viewMenu:
		short = []HelpEntry{entry(k.Up), entry(k.Down), entry(k.Enter), {Keys: "←/→", Desc: "project"}}
	case viewTenant:
		short = append([]HelpEntry{entry(k.Up), entry(k.Down), entry(k.Enter)},
			append(k.tenantShort(ctx), entry(k.Back))...)
	case viewHistory:
		short = []HelpEntry{entry(k.Up), entry(k.Down), entry(k.Back)}
	case viewInbox:
		short = []HelpEntry{entry(k.Enter), entry(k.ToggleRead), entry(k.ReadAll), entry(k.Back)}
	case viewPeople:
		short = append(k.peopleActions(ctx.May), entry(k.Back))
	case viewProject:
		short = append(k.projectShort(ctx), entry(k.Back))
	case viewIntegrations:
		short = append([]HelpEntry{entry(k.Up), entry(k.Down)},
			append(k.integrationShort(ctx), entry(k.Back))...)
	case viewServer:
		short = append(append([]HelpEntry{entry(k.Up), entry(k.Down)}, k.serverShort(ctx)...), entry(k.Back))
	case viewGlobal:
		short = append(append([]HelpEntry{entry(k.Up), entry(k.Down)}, k.globalShort(ctx)...), entry(k.Back))
	case viewAccount:
		short = k.accountShort(ctx)
	case viewTransfer:
		short = k.transferShort(ctx)
	default:
		short = []HelpEntry{entry(k.Up), entry(k.Down), entry(k.Back)}
	}
	return append(short, entry(k.Help), entry(k.Quit))
}

// projectShort offers the project screen's keys, dropping the field picker when
// the project defines no fields: a picker with nothing in it is an entry leading
// nowhere.
func (k KeyMap) projectShort(ctx ActionContext) []HelpEntry {
	out := make([]HelpEntry, 0, len(k.projectBindings()))
	for _, a := range k.projectBindings() {
		if !a.permitted(ctx.May) {
			continue
		}
		if a.desc == "custom fields" && !ctx.HasFields {
			continue
		}
		if isAccessDesc(a.desc) && !ctx.HasAccess || a.desc == descUngrant && !ctx.HasGrants {
			continue
		}
		out = append(out, a.entry())
	}
	return out
}

// claimHelp offers only the lease actions the selected task can accept: claim
// while it is free, release and renew while this session holds it, and, while
// another worker holds it, the forced reclaim if this reader may force one.
func (k KeyMap) claimHelp(ctx ActionContext) []HelpEntry {
	switch {
	case !ctx.HasTask, ctx.IsDeleted:
		return nil
	case ctx.HeldHere:
		return k.offer(ctx, gatedAction{binding: k.Release, methods: []string{"ReleaseLease"}},
			gatedAction{binding: k.Renew, methods: []string{"RenewLease"}})
	case ctx.HeldElsewhere:
		return k.offer(ctx, gatedAction{binding: k.Reclaim, methods: []string{"ForceReclaim"}})
	default:
		return k.offer(ctx, gatedAction{binding: k.Claim, methods: []string{"ClaimTask"}})
	}
}

// editHelp offers the editing actions a selected task can accept, and the
// transition only where the workflow permits one out of its current state.
func (k KeyMap) editHelp(ctx ActionContext) []HelpEntry {
	if !ctx.HasTask {
		return nil
	}
	if ctx.IsDeleted {
		return k.offer(ctx, gatedAction{binding: k.Restore, methods: []string{"RestoreTask"}})
	}
	out := k.offer(ctx, gatedAction{binding: k.Edit, methods: []string{"UpdateTask"}},
		gatedAction{binding: k.CyclePriority, methods: []string{"UpdateTask"}},
		gatedAction{binding: k.Comment, methods: []string{"AddComment"}})
	if ctx.CanTransition {
		out = append(out, k.offer(ctx, gatedAction{binding: k.Transition, methods: []string{"TransitionTask"}})...)
	}
	return append(out, k.offer(ctx, gatedAction{binding: k.Delete, methods: []string{"DeleteTask", "DeleteComment"}})...)
}

// offer keeps the bindings this reader's authority reaches.
func (k KeyMap) offer(ctx ActionContext, actions ...gatedAction) []HelpEntry {
	out := make([]HelpEntry, 0, len(actions))
	for _, a := range actions {
		if a.permitted(ctx.May) {
			out = append(out, entry(a.binding))
		}
	}
	return out
}

// accountBindings are the actions the account screen offers, each against the
// operations it calls. The keys are the board's own, so every scheme drives
// the screen without rebinding anything.
func (k KeyMap) accountBindings() []viewAction {
	return []viewAction{
		{gatedAction{binding: k.New, methods: []string{"CreateToken", "EnrolSSHKey",
			"BeginTOTPEnrolment", "RegenerateRecoveryCodes", "CreatePairing"}},
			"issue a token, enrol a key or a second factor, or pair the mobile app"},
		{gatedAction{binding: k.Delete, methods: []string{"RevokeToken", "RevokeSSHKey", "RevokeSession", "RemoveTOTP"}},
			"revoke or remove the selected row"},
		{gatedAction{binding: k.Renew, methods: []string{"RotateToken"}}, "rotate the selected token"},
	}
}

// accountActions are the account screen's bindings, as far as this reader's
// authority reaches.
func (k KeyMap) accountActions(may func(string) bool) []HelpEntry {
	out := make([]HelpEntry, 0, len(k.accountBindings()))
	for _, a := range k.accountBindings() {
		if a.permitted(may) {
			out = append(out, a.entry())
		}
	}
	return out
}

// pickerHelp relabels the inbox's keys for the token scope picker and names
// what enter does on the account screen's two inner states.
func (k KeyMap) pickerHelp() []HelpEntry {
	return []HelpEntry{
		{Keys: k.ToggleRead.Help().Key, Desc: "tick a scope"},
		{Keys: k.ReadAll.Help().Key, Desc: "tick or clear the scope's group"},
		{Keys: k.Accept.Help().Key, Desc: "issue the token, or type the enrolment code"},
	}
}

// accountShort offers the keys of whichever part of the account screen holds
// the keyboard, dropping the removal when the selected row has nothing left to
// remove.
func (k KeyMap) accountShort(ctx ActionContext) []HelpEntry {
	switch {
	case ctx.Enrolling:
		return []HelpEntry{{Keys: k.Enter.Help().Key, Desc: "type the code"},
			{Keys: k.Back.Help().Key, Desc: "abandon"}}
	case ctx.Picking:
		return []HelpEntry{entry(k.Up), entry(k.Down),
			{Keys: k.ToggleRead.Help().Key, Desc: "tick"}, {Keys: k.ReadAll.Help().Key, Desc: "tick group"},
			{Keys: k.Accept.Help().Key, Desc: "issue"}, {Keys: k.Back.Help().Key, Desc: "cancel"}}
	}
	out := []HelpEntry{entry(k.Up), entry(k.Down)}
	for _, a := range k.accountBindings() {
		if !a.permitted(ctx.May) {
			continue
		}
		if a.binding.Help().Key == k.Delete.Help().Key && !ctx.HasRows {
			continue
		}
		out = append(out, a.entry())
	}
	return append(out, entry(k.Back))
}

// transferHelp lists the transfer view's bindings. Over SSH the view starts
// nothing, so only the keys that scroll and leave it are documented there.
func (k KeyMap) transferHelp(hosted bool) []HelpEntry {
	if hosted {
		return []HelpEntry{entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Back)}
	}
	return []HelpEntry{
		entry(k.Up), entry(k.Down), entry(k.Top), entry(k.Bottom),
		{Keys: k.Enter.Help().Key, Desc: "export or import"},
		{Keys: k.Agree.Help().Key, Desc: "write the previewed import"},
		{Keys: k.Back.Help().Key, Desc: "discard the preview, or back"},
	}
}

// transferShort offers the transfer view's keys for what is on screen: the
// transfers to start, a preview to agree to, or, over SSH, commands to read.
func (k KeyMap) transferShort(ctx ActionContext) []HelpEntry {
	switch {
	case ctx.Hosted:
		return []HelpEntry{entry(k.Up), entry(k.Down), entry(k.Back)}
	case ctx.HasPlan && ctx.CanImport:
		return []HelpEntry{entry(k.Up), entry(k.Down), {Keys: k.Agree.Help().Key, Desc: "import"},
			{Keys: k.Back.Help().Key, Desc: "discard"}}
	case ctx.HasPlan:
		return []HelpEntry{entry(k.Up), entry(k.Down), {Keys: k.Back.Help().Key, Desc: "discard"}}
	default:
		return []HelpEntry{entry(k.Up), entry(k.Down), {Keys: k.Enter.Help().Key, Desc: "start"}, entry(k.Back)}
	}
}
