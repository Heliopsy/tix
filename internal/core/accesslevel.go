// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"maps"
	"slices"
	"strings"
)

// AccessLevel is how sensitive a task is. Levels are ordered: a reader whose
// ceiling is a level reads every task at or below it.
type AccessLevel string

// Access levels, least sensitive first.
const (
	// LevelPublic is readable by anyone who may read the project.
	LevelPublic AccessLevel = "public"
	// LevelInternal is ordinary work, the default for a new task.
	LevelInternal AccessLevel = "internal"
	// LevelConfidential is kept from viewers and from agents held below it.
	LevelConfidential AccessLevel = "confidential"
	// LevelRestricted is reached only by tenant admins and explicit grants.
	LevelRestricted AccessLevel = "restricted"
)

// AccessLevels lists every level, least sensitive first.
var AccessLevels = []AccessLevel{LevelPublic, LevelInternal, LevelConfidential, LevelRestricted}

// DefaultProjectLevel is the level a project gives new tasks until changed.
const DefaultProjectLevel = LevelInternal

// DefaultRoleCeilings are the ceilings of the tenant roles a tenant has not
// set one for. An admin reaches every level and has no entry.
var DefaultRoleCeilings = map[Role]AccessLevel{
	RoleViewer: LevelInternal,
	RoleMember: LevelConfidential,
}

// Valid reports whether l is a known level.
func (l AccessLevel) Valid() bool { return slices.Contains(AccessLevels, l) }

// Rank orders levels from 0 for public. An unknown or empty level ranks 0,
// which is how a task stored before levels existed reads.
func (l AccessLevel) Rank() int { return max(slices.Index(AccessLevels, l), 0) }

// LevelAt is the level of a rank, clamped to the scale.
func LevelAt(rank int) AccessLevel {
	return AccessLevels[min(max(rank, 0), len(AccessLevels)-1)]
}

// ParseAccessLevel reads a level name, ignoring case and surrounding space.
func ParseAccessLevel(s string) (AccessLevel, error) {
	l := AccessLevel(strings.ToLower(strings.TrimSpace(s)))
	if !l.Valid() {
		return "", Invalid("level %q is not one of public, internal, confidential, restricted", s).
			WithDetail(DetailField, "level")
	}
	return l, nil
}

// LowerLevel is the less sensitive of two levels.
func LowerLevel(a, b AccessLevel) AccessLevel { return LevelAt(min(a.Rank(), b.Rank())) }

// LevelCeilings are the highest levels an actor reads, per project. A nil
// value reads every level everywhere.
type LevelCeilings struct {
	// Default is the ceiling in every project not named in Projects.
	Default AccessLevel
	// Projects are the projects whose ceiling differs from Default.
	Projects map[string]AccessLevel
}

// For is the ceiling in one project.
func (c *LevelCeilings) For(projectID string) AccessLevel {
	if c == nil {
		return LevelRestricted
	}
	if l, ok := c.Projects[projectID]; ok {
		return l
	}
	return c.Default
}

// Hides reports whether a task at level in the project is above the ceiling.
func (c *LevelCeilings) Hides(projectID string, level AccessLevel) bool {
	return c != nil && level.Rank() > c.For(projectID).Rank()
}

// Unbounded reports whether the ceilings reach every level everywhere.
func (c *LevelCeilings) Unbounded() bool {
	if c == nil {
		return true
	}
	if c.Default != LevelRestricted {
		return false
	}
	for _, l := range c.Projects {
		if l != LevelRestricted {
			return false
		}
	}
	return true
}

// Narrow keeps, in every project, the lower of the two ceilings.
func (c *LevelCeilings) Narrow(other *LevelCeilings) *LevelCeilings {
	switch {
	case other == nil:
		return c.Normal()
	case c == nil:
		return other.Normal()
	}
	out := &LevelCeilings{Default: LowerLevel(c.Default, other.Default), Projects: map[string]AccessLevel{}}
	for id := range c.Projects {
		out.Projects[id] = LowerLevel(c.For(id), other.For(id))
	}
	for id := range other.Projects {
		out.Projects[id] = LowerLevel(c.For(id), other.For(id))
	}
	return out.Normal()
}

// Cap holds every ceiling to at most level.
func (c *LevelCeilings) Cap(level AccessLevel) *LevelCeilings {
	return c.Narrow(&LevelCeilings{Default: level})
}

// Normal drops the projects whose ceiling is the default, and answers nil
// when every level is reached everywhere.
func (c *LevelCeilings) Normal() *LevelCeilings {
	if c.Unbounded() {
		return nil
	}
	out := &LevelCeilings{Default: c.Default}
	for id, l := range c.Projects {
		if l != c.Default {
			if out.Projects == nil {
				out.Projects = map[string]AccessLevel{}
			}
			out.Projects[id] = l
		}
	}
	return out
}

// Equal reports whether two sets of ceilings decide the same everywhere.
func (c *LevelCeilings) Equal(other *LevelCeilings) bool {
	a, b := c.Normal(), other.Normal()
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Default == b.Default && maps.Equal(a.Projects, b.Projects)
}

// ProjectIDs lists the projects with a ceiling of their own, sorted.
func (c *LevelCeilings) ProjectIDs() []string {
	if c == nil {
		return nil
	}
	return slices.Sorted(maps.Keys(c.Projects))
}
