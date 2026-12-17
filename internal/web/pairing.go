// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"html/template"
	"net/http"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
)

// The pairing routes: the settings screen pairs the reader's own sign-in,
// the tokens screen a token of the reader's, and an actor's screen a token
// for that actor, such as a service account.
const (
	RoutePair      = "/settings/pair"
	RouteTokenPair = "/admin/tokens/pair" // #nosec G101 -- a url path, not a credential
	RouteActorPair = "/actors/{id}/pair"
)

// pairTemplate is the screen showing a pairing code once.
const pairTemplate = "pair.html"

// pairingRoutes are the three ways to pair the mobile app.
func (h *handler) pairingRoutes() []route {
	return []route{
		post(RoutePair, h.pairSignIn, "CreatePairing"),
		post(RouteTokenPair, h.pairToken, "CreatePairing"),
		post(RouteActorPair, h.pairActor, "CreatePairing", "GetActor", "ListAudit", "GetTask", "ListProjects"),
	}
}

// pairView is the pairing screen: the code to scan, the link as text, and
// when the code stops working.
type pairView struct {
	Pairing core.IssuedPairing
	QR      template.HTML
	// Back is the screen the pairing was made from.
	Back string
}

// Expires is when the code stops working.
func (v pairView) Expires() time.Time { return v.Pairing.ExpiresAt }

// Token reports a token pairing.
func (v pairView) Token() bool { return v.Pairing.Kind == core.PairingToken }

// renderPairing shows a pairing once, in the answer to the submission that
// made it. Nothing stores the code, so no screen can draw it again.
func (h *handler) renderPairing(w http.ResponseWriter, r *http.Request, issued *core.IssuedPairing,
	back string,
) error {
	issued.At(httpapi.Origin(r))
	v := pairView{Pairing: *issued, Back: back}
	if qr, err := qrSVG(issued.Link, "The pairing code for the tix mobile app, as a qr code"); err == nil {
		v.QR = qr
	}
	w.Header().Set("Referrer-Policy", "no-referrer")
	return h.render(w, r, pairTemplate, "Connect the mobile app", v)
}

// pairSignIn pairs the reader's own sign-in, from the settings screen.
func (h *handler) pairSignIn(w http.ResponseWriter, r *http.Request) error {
	issued, err := h.svc.CreatePairing(r.Context(), core.CreatePairingInput{})
	if err != nil {
		return err
	}
	return h.renderPairing(w, r, issued, RouteSettings+"#mobile")
}

// pairingInput is a token form submission as a token pairing for actor.
func pairingInput(form tokenForm, actor string) (core.CreatePairingInput, error) {
	expiresAt, err := form.expiresAt(time.Now())
	if err != nil {
		return core.CreatePairingInput{}, err
	}
	return core.CreatePairingInput{ActorID: actor, Name: form.Name, Scopes: form.Scopes, ExpiresAt: expiresAt,
		RequireClaim: form.RequireClaim}, nil
}

// pairToken pairs a token of the reader's own, from the tokens screen's
// issue form, which it shares every field with.
func (h *handler) pairToken(w http.ResponseWriter, r *http.Request) error {
	form := tokenFormOf(r)
	in, err := pairingInput(form, field(r, actorFilterParam))
	if err == nil && len(in.Scopes) == 0 {
		err = core.Invalid("a token requires at least one scope").WithDetail(core.DetailField, "scopes")
	}
	var issued *core.IssuedPairing
	if err == nil {
		issued, err = h.svc.CreatePairing(r.Context(), in)
	}
	if err != nil {
		return h.refuseToken(w, r, form, err)
	}
	return h.renderPairing(w, r, issued, tokensBack(r))
}

// pairActor pairs a token for the actor whose screen it was made from.
func (h *handler) pairActor(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	back := "/actors/" + id
	in, err := pairingInput(tokenFormOf(r), id)
	if err == nil && len(in.Scopes) == 0 {
		err = core.Invalid("a token requires at least one scope").WithDetail(core.DetailField, "scopes")
	}
	var issued *core.IssuedPairing
	if err == nil {
		issued, err = h.svc.CreatePairing(r.Context(), in)
	}
	if err != nil {
		return h.refuseIn(w, r, actorPairDialog, back, err, h.showActor)
	}
	return h.renderPairing(w, r, issued, back)
}

// actorPairDialog is the actor screen's pairing dialog.
const actorPairDialog = "actor-pair"
