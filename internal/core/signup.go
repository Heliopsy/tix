// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// SignUpMode says whether, and for which addresses, people may create their
// own accounts: auth.signup.mode.
type SignUpMode string

// The sign-up modes.
const (
	// SignUpOff offers no sign-up anywhere. It is the default.
	SignUpOff SignUpMode = "off"
	// SignUpOpen takes any well formed address.
	SignUpOpen SignUpMode = "open"
	// SignUpDomains takes only addresses at the listed domains.
	SignUpDomains SignUpMode = "domains"
)

// SignUpModes lists every sign-up mode, the default first.
var SignUpModes = []SignUpMode{SignUpOff, SignUpOpen, SignUpDomains}

// SignUpRoles are the only roles sign-up may grant.
var SignUpRoles = []Role{RoleViewer, RoleMember}

// MaxHandleLength is the longest handle sign-up accepts.
const MaxHandleLength = 32

// MaxSignUpDisplayName is the longest display name sign-up accepts, in
// characters.
const MaxSignUpDisplayName = 64

// SignUpPolicy is the operator's sign-up configuration: auth.signup.*.
type SignUpPolicy struct {
	// Mode is off, open or domains; empty is off.
	Mode SignUpMode
	// Tenant is the key of the one tenant new accounts join.
	Tenant string
	// Role is the role new accounts get; empty is viewer.
	Role Role
	// Domains are the address domains domains mode accepts, lowercased.
	Domains []string
}

// Enabled reports whether the policy offers sign-up at all.
func (p SignUpPolicy) Enabled() bool {
	return (p.Mode == SignUpOpen || p.Mode == SignUpDomains) && strings.TrimSpace(p.Tenant) != ""
}

// RoleOrDefault is the role a new account gets.
func (p SignUpPolicy) RoleOrDefault() Role {
	if p.Role == "" {
		return RoleViewer
	}
	return p.Role
}

// Accepts reports whether the policy takes an address, by its domain.
func (p SignUpPolicy) Accepts(email string) bool {
	if p.Mode != SignUpDomains {
		return true
	}
	_, domain, ok := strings.Cut(NormalEmail(email), "@")
	return ok && slices.Contains(p.Domains, domain)
}

// SignUpOffer is what a sign-in screen learns about sign-up on its tenant.
type SignUpOffer struct {
	// Role is the role a new account gets.
	Role Role `json:"role" yaml:"role"`
	// Domains are the only address domains accepted, empty when any is.
	Domains []string `json:"domains,omitempty" yaml:"domains,omitempty"`
}

// SignUpInput creates one's own account.
type SignUpInput struct {
	// Email is the sign-in address. Required.
	Email string `json:"email" yaml:"email"`
	// Password is at least 12 characters. Required.
	Password string `json:"password" yaml:"password"`
	// Handle is the short name asked for; empty derives one from the
	// address. A taken handle is replaced by the next free one.
	Handle string `json:"handle,omitempty" yaml:"handle,omitempty"`
	// DisplayName is the name shown for the person.
	DisplayName string `json:"display_name,omitempty" yaml:"display_name,omitempty"`
}

// Validate checks the input, naming the field each refusal is about.
func (in SignUpInput) Validate() error {
	if err := ValidateEmail(in.Email); err != nil {
		return err
	}
	if in.Password == "" {
		return Invalid("a password is required").WithDetail(DetailField, "password")
	}
	if len(in.Password) < MinPasswordLength {
		return Invalid("password must be at least %d characters", MinPasswordLength).WithDetail(DetailField, "password")
	}
	if h := strings.TrimSpace(in.Handle); h != "" {
		if err := ValidateHandle(h); err != nil {
			return err
		}
	}
	name := strings.TrimSpace(in.DisplayName)
	if utf8.RuneCountInString(name) > MaxSignUpDisplayName || strings.ContainsFunc(name, isControl) {
		return Invalid("display name must be at most %d characters, without control characters",
			MaxSignUpDisplayName).WithDetail(DetailField, "display_name")
	}
	return nil
}

var handleShape = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

// ValidateHandle refuses a handle someone typed that is not lowercase
// letters, digits, ".", "_" and "-", starting with a letter or digit, at most
// MaxHandleLength long. Case is ignored: handles are stored lowercased.
func ValidateHandle(handle string) error {
	h := strings.ToLower(strings.TrimSpace(handle))
	if len(h) > MaxHandleLength || !handleShape.MatchString(h) {
		return Invalid("a handle is up to %d lowercase letters, digits, dots, dashes and underscores, "+
			"starting with a letter or digit", MaxHandleLength).WithDetail(DetailField, "handle")
	}
	return nil
}

// SignUpReceipt is the answer to every accepted sign-up, the same whether the
// address was free or not.
type SignUpReceipt struct {
	// Email is the address as it was read, trimmed and lowercased.
	Email string `json:"email" yaml:"email"`
	// Message tells the person what to do next.
	Message string `json:"message" yaml:"message"`
}

// SignUpMessage is every receipt's message.
const SignUpMessage = "if this address was not registered already, its account is ready: sign in with it and the password you chose"

// SignUpService lets a person create their own account where the operator
// allows it.
type SignUpService interface {
	// SignUp creates an account with a password, without a credential, in
	// the tenant the server's auth.signup.tenant names, at the role
	// auth.signup.role names (viewer unless member). It is not found unless
	// auth.signup.mode is open or domains, the request resolved to that
	// tenant, and the tenant takes passwords. The answer is the same whether
	// the address was free or already held by an account: nothing tells the
	// caller which. A taken handle is replaced by the next free one. It does
	// not sign the person in.
	SignUp(ctx context.Context, in SignUpInput) (*SignUpReceipt, error)
}
