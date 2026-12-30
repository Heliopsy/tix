// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strconv"
	"strings"

	"github.com/heliopsy/tix/internal/core"
)

// promptKind names the free-text input the interface has open, if any. The
// filter bar was the first of these; every later action that needs text reuses
// the same input rather than growing a second mechanism. A prompt whose spec
// is multi-line draws a taller field inside the same panel.
type promptKind int

// The free-text inputs.
const (
	promptNone promptKind = iota
	promptFilter
	promptNewTask
	promptComment
	promptCommentEdit
	promptReact
	promptTag
	promptUntag
	promptDependency
	promptNewProject
	promptActivityFilter
	promptTenant
	promptProjectName
	promptProjectKey
	promptProjectDesc
	promptProjectIcon
	promptNewField
	promptArtifact
	promptTenantName
	promptDomain
	promptProjectColour
	promptTenantAccent
	promptSaveFilter
	promptCheck
	promptSnooze
	promptTenantArtifactMax
	promptTenantArtifactTypes
	promptTenantSessionTTL
	promptTenantSessionIdle
	promptTenantSessionRemember
)

// PromptSpec is how one input introduces itself.
//
// Field is what the one answer is called, so a single-value prompt renders as
// a form with one field rather than as a second idiom the reader has to learn
// separately. Title names the panel, and is the Prompt without its colon.
//
// Multiline marks a field holding prose rather than a value. Enter inserts a
// newline there instead of applying, so the panel's legend names the key that
// does apply.
type PromptSpec struct {
	Prompt      string
	Placeholder string
	Limit       int
	Field       string
	Multiline   bool
}

// Title names the panel an input opens in.
func (s PromptSpec) Title() string { return strings.TrimSuffix(strings.TrimSpace(s.Prompt), ":") }

// promptSpecs describes every input. An input that is not listed is not open.
var promptSpecs = map[promptKind]PromptSpec{
	promptFilter: {Prompt: "filter: ", Placeholder: "status:todo is:unclaimed text", Limit: 512, Field: "expression"},
	// The new task is a quick-add line: a title with its attributes typed in.
	promptNewTask: {Prompt: "new task: ", Placeholder: "title, then !high #tag @handle due:fri +project ^parent-1 status:doing", Limit: core.MaxTitleLength, Field: "title"},

	// A comment is prose and often runs to paragraphs, so it takes the tall
	// field rather than one clipped line.
	promptComment:     {Prompt: "comment: ", Placeholder: "what you want to record", Limit: 4096, Field: "comment", Multiline: true},
	promptCommentEdit: {Prompt: "edit comment: ", Placeholder: "what the comment should say", Limit: 4096, Field: "comment", Multiline: true},
	promptReact:       {Prompt: "react: ", Placeholder: "one emoji, such as 👍; one you already left is taken back", Limit: 64, Field: "emoji"},

	promptSnooze:     {Prompt: "snooze until: ", Placeholder: "later, tomorrow, next-week, 3d or 2026-12-01 14:00", Limit: 64, Field: "time"},
	promptTag:        {Prompt: "add tag: ", Placeholder: "tag to attach", Limit: 128, Field: "tag"},
	promptCheck:      {Prompt: "tick item: ", Placeholder: "checklist item number; a ticked item is cleared", Limit: 6, Field: "item"},
	promptUntag:      {Prompt: "remove tag: ", Placeholder: "tag to detach", Limit: 128, Field: "tag"},
	promptDependency: {Prompt: "depends on: ", Placeholder: "task ref, such as infra-42", Limit: 128, Field: "task ref"},
	promptNewProject: {Prompt: "new project: ", Placeholder: "key and name, such as: infra Infrastructure", Limit: 256, Field: "key and name"},

	// The activity bar takes the audit filter's own grammar rather than the
	// task filter's: an event has a kind and an actor, and no status, tag or
	// due date to ask about.
	promptActivityFilter: {Prompt: "activity: ", Placeholder: "project:INFRA kind:task actor:@ada since:7d -action:task.update word", Limit: 512, Field: "expression"},
	promptTenant:         {Prompt: "tenant: ", Placeholder: "tenant key, such as acme", Limit: 128, Field: "tenant key"},

	// The project screen's own inputs. Each is seeded with the value it would
	// replace, so an edit starts from what is there rather than from blank.
	promptProjectName: {Prompt: "project name: ", Placeholder: "what this project is called", Limit: 256, Field: "name"},
	// A new key renames every task reference; the old key keeps resolving.
	promptProjectKey: {Prompt: "project key: ", Placeholder: "letters, digits, - and _; old references keep working", Limit: 64, Field: "key"},
	// A project's description is prose too, and the one prose field that screen
	// has.
	promptProjectDesc: {Prompt: "description: ", Placeholder: "what this project is for", Limit: 1024, Field: "description", Multiline: true},
	promptProjectIcon: {Prompt: "icon: ", Placeholder: "one or two characters, such as \u25b2", Limit: core.MaxProjectIconRunes, Field: "icon"},
	promptNewField:    {Prompt: "new field: ", Placeholder: "key and label, such as: severity Severity", Limit: 256, Field: "key and label"},

	// The artifact's name. Its kind is the one answer drawn from a fixed set,
	// so the form asks that and this asks the part no fixed list can hold.
	promptArtifact: {Prompt: "artifact name: ", Placeholder: "what this output is called", Limit: 256, Field: "name"},

	// The tenant screen's own inputs. A tenant's name is seeded with the name
	// it would replace; a hostname is new every time and is seeded with
	// nothing.
	promptTenantName: {Prompt: "tenant name: ", Placeholder: "what this tenant is called", Limit: 256, Field: "name"},
	promptDomain:     {Prompt: "hostname: ", Placeholder: "hostname that resolves here, such as acme.example", Limit: 253, Field: "hostname"},

	// A custom project colour, the one colour no fixed list can hold.
	promptProjectColour: {Prompt: "custom colour: ", Placeholder: "#rrggbb, such as #1a7f5a", Limit: 7, Field: "colour"},
	promptTenantAccent:  {Prompt: "custom accent: ", Placeholder: "#rrggbb, such as #7a3ef0", Limit: 7, Field: "accent"},

	// The tenant's artifact limits, each seeded with its current value; empty
	// hands the limit back to the server.
	promptTenantArtifactMax: {Prompt: "largest artifact file: ", Placeholder: "such as 5MiB; empty uses the server's",
		Limit: 32, Field: "size"},
	promptTenantArtifactTypes: {Prompt: "accepted artifact types: ", Placeholder: "such as image/*,application/pdf; empty uses the server's",
		Limit: 1024, Field: "types"},

	// The tenant's session settings, each seeded with its current value;
	// empty hands the setting back to the server.
	promptTenantSessionTTL: {Prompt: "sign-in lasts: ", Placeholder: "such as 8h; empty uses the server's",
		Limit: 32, Field: "duration"},
	promptTenantSessionIdle: {Prompt: "sign out when idle for: ", Placeholder: "such as 30m; empty uses the server's",
		Limit: 32, Field: "duration"},
	promptTenantSessionRemember: {Prompt: "keep me signed in lasts: ", Placeholder: "such as 7d, or off; empty uses the server's",
		Limit: 32, Field: "duration"},

	// The name the board's filter is kept under, listed in the browser's
	// sidebar and in s here.
	promptSaveFilter: {Prompt: "save filter as: ", Placeholder: "a name, such as my overdue work", Limit: core.MaxSavedFilterName, Field: "name"},
}

// Spec describes an input, reporting whether the kind names one at all.
func (k promptKind) Spec() (PromptSpec, bool) {
	spec, ok := promptSpecs[k]
	return spec, ok
}

// NeedsTask reports whether an input acts on the selected task rather than on
// the board as a whole.
func (k promptKind) NeedsTask() bool {
	switch k {
	case promptNone, promptFilter, promptActivityFilter, promptTenant, promptNewTask, promptNewProject,
		promptProjectName, promptProjectKey, promptProjectDesc, promptProjectIcon, promptNewField,
		promptTenantName, promptDomain, promptProjectColour, promptTenantAccent, promptSaveFilter,
		promptTenantArtifactMax, promptTenantArtifactTypes,
		promptTenantSessionTTL, promptTenantSessionIdle, promptTenantSessionRemember:
		return false
	default:
		return true
	}
}

// choiceKind names the numbered picker the interface has open, if any.
type choiceKind int

// The numbered pickers.
const (
	choiceNone choiceKind = iota
	choiceTransition
	choicePriority
	choiceShare
	choiceLevel
)

// Prompt introduces a picker.
func (k choiceKind) Prompt() string {
	switch k {
	case choiceTransition:
		return "transition to: "
	case choicePriority:
		return "set priority: "
	case choiceShare:
		return "share: "
	case choiceLevel:
		return "set access level: "
	default:
		return ""
	}
}

// Field is what a picker's one answer is called, so the numbered picker reads
// as the same label-and-value shape every other input mode uses.
func (k choiceKind) Field() string {
	switch k {
	case choiceTransition:
		return "state"
	case choicePriority:
		return "priority"
	case choiceShare:
		return "copy"
	case choiceLevel:
		return "level"
	default:
		return "value"
	}
}

// Choice is one numbered option, with the value it stands for.
type Choice struct {
	Label string
	Value string
}

// TransitionChoices offers every state a workflow reaches from here, the
// adjacent ones and the ones reachable through them.
//
// The adjacent states come first, because the walk is breadth first, so a
// single hop still costs the one digit it always cost and a route is a digit
// further down the same list. A route names the journey in its own label, so
// the states it passes through are read before the key is pressed rather than
// found in the trail afterwards.
func TransitionChoices(def *core.WorkflowDefinition, from string) []Choice {
	if def == nil {
		return nil
	}
	routes := core.Routes(*def, from)
	out := make([]Choice, 0, len(routes))
	for _, r := range routes {
		out = append(out, Choice{Label: routeLabel(r), Value: r.Value()})
	}
	return out
}

// routeLabel names a route on one line of the picker: the destination, and for
// a route through another state the whole path and how many moves it is.
func routeLabel(r core.Route) string {
	label := core.StateLabel(r.To)
	if !r.MultiHop() {
		return label
	}
	return label + " via " + strings.Join(r.Labels()[:len(r.Via)], " \u2192 ") +
		" (" + strconv.Itoa(r.Hops()) + " steps)"
}

// PriorityChoices offers every priority, named the way the CLI names them.
func PriorityChoices() []Choice {
	out := make([]Choice, 0, 5)
	for p := core.PriorityHighest; p <= core.PriorityLowest; p++ {
		out = append(out, Choice{Label: PriorityLabel(p), Value: strconv.Itoa(int(p))})
	}
	return out
}

// LevelChoices offers every access level, least sensitive first. The service
// refuses one above the reader's ceiling.
func LevelChoices() []Choice {
	out := make([]Choice, 0, len(core.AccessLevels))
	for _, l := range core.AccessLevels {
		out = append(out, Choice{Label: string(l), Value: string(l)})
	}
	return out
}

// NextPriority is the priority one place down the scale, wrapping from the
// lowest back to the highest. A cycle that stopped at the bottom would leave a
// reader who overshot unable to climb back without the picker.
func NextPriority(p core.Priority) core.Priority {
	if p < core.PriorityHighest || p >= core.PriorityLowest {
		return core.PriorityHighest
	}
	return p + 1
}

// ChoiceLabels numbers the options on offer.
func ChoiceLabels(choices []Choice) []string {
	out := make([]string, 0, len(choices))
	for i, c := range choices {
		out = append(out, strconv.Itoa(i+1)+") "+c.Label)
	}
	return out
}

// ChoiceAt resolves a key press onto the option it picks.
func ChoiceAt(choices []Choice, press string) (Choice, bool) {
	n := digit(press)
	if n < 1 || n > len(choices) {
		return Choice{}, false
	}
	return choices[n-1], true
}

// SplitProjectEntry separates a project's key from its name, the way the CLI
// takes them as two arguments. A name is optional; the key then stands alone.
func SplitProjectEntry(text string) (key, name string) {
	fields := strings.Fields(text)
	if len(fields) == 0 {
		return "", ""
	}
	return fields[0], strings.Join(fields[1:], " ")
}
