// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"
	"slices"

	"github.com/heliopsy/tix/internal/core"
)

// webhookRoutes are the webhook endpoint and delivery log screens.
func (h *handler) webhookRoutes() []route {
	return []route{
		get(RouteWebhooks, "webhooks.html", h.showWebhooks, "ListWebhooks", "ListDeliveries"),
		post(RouteWebhooks, h.putWebhook, "PutWebhook"),
		post(RouteWebhookDelete, h.deleteWebhook, "DeleteWebhook"),
		post(RouteWebhookPing, h.pingWebhook, "PingWebhook"),
		post(RouteWebhookOwner, h.setWebhookOwner, "ListWebhooks", "PutWebhook"),
		post(RouteRedeliver, h.redeliver, "RedeliverWebhook"),
	}
}

// webhooksView is what the webhook screen renders. No stored signing secret
// reaches it, because the endpoint record does not carry one outward; the one
// exception is Secret below, which is a value the store has never disclosed.
type webhooksView struct {
	Endpoints  []core.WebhookEndpoint
	Deliveries []core.WebhookDelivery
	// Names label each endpoint's owner.
	Names actorNames

	// Secret is a signing secret tix generated for an endpoint just saved,
	// shown once because nothing can read it back afterwards. It is nil
	// whenever the operator supplied their own, since then tix knows nothing
	// the operator does not.
	Secret *oneTimeSecret

	// Pager is the delivery log's position control. The endpoint table above
	// it is not paginated -- ListWebhooks returns the tenant's endpoints
	// whole -- so the one control on this screen belongs to the log.
	Pager pager
}

// showWebhooks renders the endpoints and the delivery log.
func (h *handler) showWebhooks(w http.ResponseWriter, r *http.Request) error {
	endpoints, err := h.svc.ListWebhooks(r.Context())
	if err != nil {
		return err
	}
	owners := make([]string, 0, len(endpoints))
	for i := range endpoints {
		endpoints[i].Secret = ""
		owners = append(owners, endpoints[i].CreatedBy)
	}
	size := h.rowsPerPage(r)
	read := func(cursor string, limit int) ([]core.WebhookDelivery, string, error) {
		return h.svc.ListDeliveries(r.Context(), core.DeliveryFilter{Page: core.Page{Cursor: cursor, Limit: limit}})
	}
	pos, err := locate(r, size, walkOf(read))
	if err != nil {
		return err
	}
	deliveries, next, err := read(pos.Cursor, size)
	if err != nil {
		return err
	}
	return h.render(w, r, "webhooks.html", "Webhooks",
		webhooksView{Endpoints: endpoints, Deliveries: deliveries, Names: h.resolveActors(r, owners...),
			Secret: generatedWebhookSecret(generatedSecret(w, r)),
			Pager:  newPager(r, RouteWebhooks, next, len(deliveries), "deliveries", SizeParam).counted(pos, size)})
}

// generatedWebhookSecretCookie carries a generated signing secret to the
// screen that shows it once, so the value never appears in a URL or in the
// audit trail.
// #nosec G101 -- the name of a cookie, not a credential.
const generatedWebhookSecretCookie = "tix_webhook_secret"

// generatedSecret reads and clears the one-time signing secret cookie.
func generatedSecret(w http.ResponseWriter, r *http.Request) string {
	return readOneTimeCookie(w, r, generatedWebhookSecretCookie, RouteWebhooks)
}

// putWebhook registers or updates a delivery endpoint, and carries a secret
// tix generated to the screen that shows it once.
//
// An owner is named only on the owner form, setWebhookOwner.
//
// The service returns a secret only when it minted one, which is only when the
// operator left the field blank. An operator who supplied their own is shown
// nothing: they already hold it, and echoing it back would put a value they
// chose into a response for no gain.
func (h *handler) putWebhook(w http.ResponseWriter, r *http.Request) error {
	in := core.WebhookInput{
		ID:         field(r, "id"),
		URL:        field(r, "url"),
		Secret:     r.PostFormValue("secret"),
		EventTypes: fieldList(r, "event_types"),
		Active:     checked(r, "active"),
	}
	saved, err := h.svc.PutWebhook(r.Context(), in)
	if err != nil {
		return h.refuseIn(w, r, "webhook-new", RouteWebhooks, err, h.showWebhooks)
	}
	if saved != nil && saved.SigningSecret != "" {
		// #nosec G124 -- one-time value, HttpOnly, cleared by the screen that shows it
		http.SetCookie(w, oneTimeCookie(generatedWebhookSecretCookie, RouteWebhooks,
			saved.SigningSecret, h.secureCookie(r)))
	}
	redirect(w, r, RouteWebhooks, "endpoint saved")
	return nil
}

// deleteWebhook removes a delivery endpoint.
func (h *handler) deleteWebhook(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteWebhook(r.Context(), field(r, "id")); err != nil {
		return err
	}
	redirect(w, r, RouteWebhooks, "endpoint deleted")
	return nil
}

// redeliver queues a fresh attempt for one delivery.
func (h *handler) redeliver(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.RedeliverWebhook(r.Context(), field(r, "id")); err != nil {
		return err
	}
	redirect(w, r, RouteWebhooks, "redelivery queued")
	return nil
}

// pingWebhook sends one endpoint a test delivery and says how it went. The
// delivery itself is in the log below, with the endpoint's answer.
func (h *handler) pingWebhook(w http.ResponseWriter, r *http.Request) error {
	d, err := h.svc.PingWebhook(r.Context(), field(r, "id"))
	if err != nil {
		return err
	}
	redirect(w, r, RouteWebhooks, pingFlash(d.Status))
	return nil
}

// pingFlash is what the screen says about a ping's delivery.
func pingFlash(s core.DeliveryStatus) string {
	switch s {
	case core.DeliveryDelivered:
		return "ping delivered"
	case core.DeliveryFailed:
		return "ping failed"
	default:
		return "ping queued"
	}
}

// setWebhookOwner gives an endpoint the owner whose sight decides which task
// events it is sent, keeping everything else it holds.
func (h *handler) setWebhookOwner(w http.ResponseWriter, r *http.Request) error {
	endpoints, err := h.svc.ListWebhooks(r.Context())
	if err != nil {
		return err
	}
	id := field(r, "id")
	i := slices.IndexFunc(endpoints, func(e core.WebhookEndpoint) bool { return e.ID == id })
	if i < 0 {
		return core.NotFound("webhook %q", id)
	}
	e := endpoints[i]
	in := core.WebhookInput{ID: e.ID, URL: e.URL, EventTypes: e.EventTypes, Active: e.Active, Owner: field(r, "owner")}
	if _, err := h.svc.PutWebhook(r.Context(), in); err != nil {
		return err
	}
	redirect(w, r, RouteWebhooks, "owner saved")
	return nil
}
