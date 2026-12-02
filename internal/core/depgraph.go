// SPDX-License-Identifier: AGPL-3.0-or-later

package core

// MaxDependencyGraphNodes bounds how many tasks one dependency graph carries,
// the task asked about included. A walk that reaches more stops there and
// reports itself truncated.
const MaxDependencyGraphNodes = 200

// DependencyGraph is the dependency graph around one task: every task it
// waits on, transitively, and every task that waits on it, transitively.
type DependencyGraph struct {
	// Root is the reference of the task the graph was asked about.
	Root string `json:"root" yaml:"root"`
	// Nodes are the tasks drawn, ordered by layer and then by reference.
	Nodes []DependencyNode `json:"nodes" yaml:"nodes"`
	// Edges are the dependencies between drawn tasks, ordered by the waiting
	// task and then by the task waited on.
	Edges []DependencyEdge `json:"edges" yaml:"edges"`
	// Truncated reports that the walk stopped at MaxDependencyGraphNodes and
	// more tasks are connected than were drawn.
	Truncated bool `json:"truncated" yaml:"truncated"`
}

// DependencyNode is one task of a dependency graph.
type DependencyNode struct {
	// Ref is the task's reference.
	Ref string `json:"ref" yaml:"ref"`
	// Title is the task's title.
	Title string `json:"title" yaml:"title"`
	// Status is the key of the task's state.
	Status string `json:"status" yaml:"status"`
	// Category is the category of that state in the task's own workflow.
	Category StateCategory `json:"category,omitempty" yaml:"category,omitempty"`
	// Finished reports that the state is terminal, so the task no longer
	// holds up anything that waits on it.
	Finished bool `json:"finished" yaml:"finished"`
	// Blocked reports that the task waits on at least one unfinished task.
	Blocked bool `json:"blocked" yaml:"blocked"`
	// Layer places the task relative to the root: negative for what the root
	// waits on, the longest chain of dependencies away; zero for the root;
	// positive for what waits on the root.
	Layer int `json:"layer" yaml:"layer"`
}

// DependencyEdge is one dependency between two tasks of a graph.
type DependencyEdge struct {
	// Task is the reference of the task that waits.
	Task string `json:"task" yaml:"task"`
	// DependsOn is the reference of the task it waits on.
	DependsOn string `json:"depends_on" yaml:"depends_on"`
}
