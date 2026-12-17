// SPDX-License-Identifier: AGPL-3.0-or-later

package core

// The handles of the actors tix creates for itself. A bootstrap finds its
// actor by handle, so none of them may be taken by a person or an agent.
const (
	// LocalActorHandle is the actor a command line holding the database
	// acts as when it presents no token.
	LocalActorHandle = "local"
	// VisitorActorHandle is the actor of a public SSH sandbox.
	VisitorActorHandle = "visitor"
	// SystemActorHandle is the author of what an import writes.
	SystemActorHandle = "system"
)

// BuiltInActor reports whether an actor found under a reserved handle is the
// one tix created for itself: a user kind with no account and no owner. A
// bootstrap adopting anything else would hand its authority to whoever made it.
func BuiltInActor(a *Actor) bool {
	return a != nil && a.Kind == ActorUser && a.UserID == "" && a.OwnerID == ""
}

// ReservedHandle reports whether a handle belongs to an actor tix creates for
// itself, and so is refused for anybody else.
func ReservedHandle(handle string) bool {
	switch handle {
	case LocalActorHandle, VisitorActorHandle, SystemActorHandle, SCIMAgentHandle:
		return true
	}
	return false
}
