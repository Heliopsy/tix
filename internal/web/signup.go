// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"
	"slices"

	"github.com/heliopsy/tix/internal/core"
)

// signUpTemplate is the public sign-up page.
const signUpTemplate = "signup.html"

// SignedUpParam marks the sign-in screen a completed sign-up lands on, which
// then says the same thing whatever the sign-up found.
const SignedUpParam = "signed_up"

// signUpFields are the controls the sign-up form draws. A refusal naming any
// other field is shown above the form, so none is ever dropped.
var signUpFields = []string{"email", "password", "confirm", "handle", "display_name"}

// signUpView is what the sign-up page renders. It never carries a password
// back to the page.
type signUpView struct {
	Offer       core.SignUpOffer
	Email       string
	Handle      string
	DisplayName string
	Errors      fieldErrors
}

// showSignUp draws the sign-up form where the tenant offers sign-up, and the
// not found page everywhere else.
func (h *handler) showSignUp(w http.ResponseWriter, r *http.Request) error {
	offer, err := h.signUpOffer(r)
	if err != nil {
		return err
	}
	return h.renderSignUp(w, r, http.StatusOK, signUpView{Offer: *offer})
}

// doSignUp submits the form. The service decides whether sign-up is offered,
// so a post to a server that offers none is the same not found as the page.
func (h *handler) doSignUp(w http.ResponseWriter, r *http.Request) error {
	in := core.SignUpInput{Email: field(r, "email"), Password: r.PostFormValue("password"),
		Handle: field(r, "handle"), DisplayName: field(r, "display_name")}
	v := signUpView{Email: in.Email, Handle: in.Handle, DisplayName: in.DisplayName}
	if in.Password != r.PostFormValue("confirm") {
		offer, err := h.signUpOffer(r)
		if err != nil {
			return err
		}
		v.Offer = *offer
		v.Errors = fieldErrors{"confirm": "the two passwords do not match"}
		return h.renderSignUp(w, r, http.StatusUnprocessableEntity, v)
	}
	if _, err := h.svc.SignUp(r.Context(), in); err != nil {
		if !correctable(err) {
			return err
		}
		if offer, oerr := h.signUpOffer(r); oerr == nil {
			v.Offer = *offer
		}
		name := core.FieldOf(err)
		if !slices.Contains(signUpFields, name) {
			name = ""
		}
		v.Errors = fieldErrors{name: safeMessage(err, core.KindOf(err))}
		return h.renderSignUp(w, r, core.KindOf(err).HTTPStatus(), v)
	}
	http.Redirect(w, r, RouteLogin+"?"+SignedUpParam+"=1", http.StatusSeeOther)
	return nil
}

// signUpOffer is the tenant's sign-up offer, or not found while there is
// none.
func (h *handler) signUpOffer(r *http.Request) (*core.SignUpOffer, error) {
	options, err := h.svc.SignInOptions(r.Context())
	if err != nil {
		return nil, err
	}
	if options.SignUp == nil {
		return nil, core.NotFound("self sign-up is not offered here; ask an administrator for an account")
	}
	return options.SignUp, nil
}

// renderSignUp draws the sign-up page.
func (h *handler) renderSignUp(w http.ResponseWriter, r *http.Request, status int, v signUpView) error {
	return h.renderStatus(w, r, status, signUpTemplate, "Create an account", v)
}
