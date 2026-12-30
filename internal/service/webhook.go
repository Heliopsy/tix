// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"crypto/rand"
	"encoding/base32"
	"net"
	"net/url"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/outbox"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
	"github.com/heliopsy/tix/internal/webhook"
)

// Event types for webhook administration.
const (
	eventWebhookPut         core.EventType = "webhook.put"
	eventWebhookDeleted     core.EventType = "webhook.deleted"
	eventWebhookRedelivered core.EventType = "webhook.redelivered"
)

// Audit actions for webhook administration.
const (
	auditWebhookPut       = "webhook.put"
	auditWebhookDelete    = "webhook.delete"
	auditWebhookRedeliver = "webhook.redeliver"
	auditWebhookPing      = "webhook.ping"
)

// webhookSecretBytes is the entropy behind a generated signing secret.
const webhookSecretBytes = 32

// webhookSubject names webhook endpoints in the audit log.
const webhookSubject = "webhook"

// deliverySubject names deliveries in the audit log.
const deliverySubject = "webhook_delivery"

var webhookSecretEncoding = base32.StdEncoding.WithPadding(base32.NoPadding)

// deliverySortFields lists the fields a delivery listing may be ordered by.
var deliverySortFields = map[string]bool{"created_at": true, "next_attempt_at": true}

// newWebhookSecret mints a signing secret for an endpoint registered without
// one. The value is shown to its registrar once and is never readable again.
func newWebhookSecret() (string, error) {
	buf := make([]byte, webhookSecretBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", core.Internal("generating webhook signing secret").Wrap(err)
	}
	return strings.ToLower(webhookSecretEncoding.EncodeToString(buf)), nil
}

// webhookGuard is the network policy a tenant-supplied delivery target is held
// to. The allowance is read from the operator's construction option and is
// never reachable from tenant input.
func (l *Local) webhookGuard() webhook.Guard {
	p := l.egress
	if l.allowPrivateWebhookTargets {
		p.AllowPrivate = true
	}
	return webhook.GuardFor(p)
}

// checkTransport refuses a plaintext target the guard has not already allowed,
// because a delivery body carries task content and a signature that a network
// observer could replay. An operator with a terminating proxy opts out through
// the construction option.
func checkTransport(raw string, allowInsecure bool) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return core.Invalid("webhook url %q is not a valid url", raw)
	}
	if u.Scheme != "http" || allowInsecure {
		return nil
	}
	if isLoopbackHost(u.Hostname()) {
		return nil
	}
	return core.Invalid("webhook url %q must use https; deliveries carry task content", raw)
}

// checkWebhookTarget holds a delivery target and its event filter to what
// registering an endpoint is held to, signing secret aside.
func (l *Local) checkWebhookTarget(url string, eventTypes []string) error {
	if err := webhook.ValidateTarget(l.webhookGuard(), url, eventTypes); err != nil {
		return err
	}
	return checkTransport(url, l.allowInsecureWebhooks)
}

// isLoopbackHost reports a loopback literal or name. Whether a loopback target
// may be registered at all is the guard's decision, not this one; this only
// decides whether plaintext is tolerable once it has been.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(strings.TrimSuffix(host, "."), "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// sanitizedWebhookURL is what a subscriber may be told about an endpoint's
// target: scheme, host and path only. Userinfo is already refused at
// registration, and the query string is dropped here because a receiver
// commonly puts a shared token in one, and a webhook event reaches every
// matching endpoint rather than only the endpoint it describes.
func sanitizedWebhookURL(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || !u.IsAbs() {
		return ""
	}
	clean := url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path}
	return clean.String()
}

// webhookPayload describes an endpoint change to subscribers. It carries no
// signing secret and no part of the url that could be a credential, since an
// event is delivered to every matching endpoint rather than only this one.
func webhookPayload(e core.WebhookEndpoint) map[string]any {
	return map[string]any{
		"url":         sanitizedWebhookURL(e.URL),
		"active":      e.Active,
		"event_types": e.EventTypes,
	}
}

// PutWebhook registers a delivery endpoint or updates one by identifier. A
// registration that supplies no secret gets a generated one, returned in the
// result exactly once so it can be configured on the receiving end; no later
// read ever discloses it.
func (l *Local) PutWebhook(ctx context.Context, in core.WebhookInput) (*core.IssuedWebhook, error) {
	actor, err := l.authorize(ctx, authz.ActionWebhookAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}

	var (
		out       core.WebhookEndpoint
		generated bool
	)
	err = l.write(ctx, actor, func(m *mutation) error {
		var before any
		secret := strings.TrimSpace(in.Secret)
		owner := actor.ID
		if in.ID != "" {
			existing, err := m.tx.GetWebhook(ctx, in.ID)
			if err != nil {
				return err
			}
			before = webhook.Redact(*existing)
			if secret == "" {
				secret = existing.Secret
			}
			owner = existing.CreatedBy
		}
		if strings.TrimSpace(in.Owner) != "" {
			named, err := lookupActor(ctx, m.tx, in.Owner)
			if err != nil {
				return core.OnField(err, "owner")
			}
			if _, err := m.tx.GetMember(ctx, named.ID); err != nil {
				return core.OnField(err, "owner")
			}
			owner = named.ID
		}
		if secret == "" {
			secret, err = newWebhookSecret()
			if err != nil {
				return err
			}
			generated = true
		}

		e := core.WebhookEndpoint{
			ID:         in.ID,
			URL:        strings.TrimSpace(in.URL),
			Secret:     secret,
			EventTypes: in.EventTypes,
			Active:     in.Active,
			CreatedBy:  owner,
		}
		if err := webhook.ValidateEndpoint(l.webhookGuard(), e); err != nil {
			return err
		}
		if err := checkTransport(e.URL, l.allowInsecureWebhooks); err != nil {
			return err
		}
		if err := m.tx.PutWebhook(ctx, &e); err != nil {
			return err
		}
		out = e
		return m.Record(auditWebhookPut, eventWebhookPut, webhookSubject, e.ID, "",
			before, webhook.Redact(e), webhookPayload(e))
	})
	if err != nil {
		return nil, err
	}

	result := core.IssuedWebhook{WebhookEndpoint: webhook.Redact(out)}
	capOwnerless(actor, &result.WebhookEndpoint)
	if generated {
		withholdReplay(ctx)
		result.SigningSecret = out.Secret
	}
	return &result, nil
}

// ListWebhooks returns this tenant's delivery endpoints without their secrets.
func (l *Local) ListWebhooks(ctx context.Context) ([]core.WebhookEndpoint, error) {
	actor, err := l.authorize(ctx, authz.ActionWebhookAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	out := []core.WebhookEndpoint{}
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		endpoints, err := tx.ListWebhooks(ctx)
		if err != nil {
			return err
		}
		out = webhook.RedactAll(endpoints)
		return nil
	}); err != nil {
		return nil, err
	}
	for i := range out {
		capOwnerless(actor, &out[i])
	}
	return out, nil
}

// capOwnerless marks, while levels are on, an endpoint with no owner as sent
// public tasks only, which is what the queue holds it to.
func capOwnerless(actor *core.Actor, e *core.WebhookEndpoint) {
	if actor.LevelsOn && e.CreatedBy == "" {
		e.Ceiling = core.LevelPublic
	}
}

// DeleteWebhook removes a delivery endpoint and its queue.
func (l *Local) DeleteWebhook(ctx context.Context, id string) error {
	actor, err := l.authorize(ctx, authz.ActionWebhookAdmin, authz.Resource{})
	if err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return core.Invalid("webhook identifier is required")
	}
	return l.write(ctx, actor, func(m *mutation) error {
		existing, err := m.tx.GetWebhook(ctx, id)
		if err != nil {
			return err
		}
		if err := m.tx.DeleteWebhook(ctx, id); err != nil {
			return err
		}
		return m.Record(auditWebhookDelete, eventWebhookDeleted, webhookSubject, id, "",
			webhook.Redact(*existing), nil, webhookPayload(*existing))
	})
}

// deliveryPage normalizes a delivery filter's page, defaulting to the newest
// attempts first.
func deliveryPage(f core.DeliveryFilter) (core.DeliveryFilter, error) {
	if f.Page.Sort == "" {
		f.Page.Sort = core.SortCreatedAt
	}
	if f.Page.Direction == "" {
		f.Page.Direction = core.Descending
	}
	if !deliverySortFields[f.Page.Sort] {
		return f, core.Invalid("cannot sort deliveries by %q", f.Page.Sort)
	}
	page, err := f.Page.Normalize()
	if err != nil {
		return f, err
	}
	if err := mustCursorMatch(page); err != nil {
		return f, err
	}
	f.Page = page
	return f, nil
}

// nextDeliveryCursor returns the cursor for the page after these deliveries.
func nextDeliveryCursor(page core.Page, items []core.WebhookDelivery) string {
	if len(items) == 0 || len(items) < page.Limit {
		return ""
	}
	last := items[len(items)-1]
	value := sqlb.TimeText(last.CreatedAt)
	if page.Sort == "next_attempt_at" {
		value = sqlb.TimeText(last.NextAttemptAt)
	}
	return core.Cursor{
		SortValue: value,
		ID:        last.ID,
		Sort:      page.Sort,
		Direction: page.Direction,
	}.Encode()
}

// ListDeliveries returns one keyset-paginated page of the delivery log and the
// cursor for the next.
func (l *Local) ListDeliveries(ctx context.Context, f core.DeliveryFilter) ([]core.WebhookDelivery, string, error) {
	actor, err := l.authorize(ctx, authz.ActionWebhookAdmin, authz.Resource{})
	if err != nil {
		return nil, "", err
	}
	filter, err := deliveryPage(f)
	if err != nil {
		return nil, "", err
	}
	out := []core.WebhookDelivery{}
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		rows, err := tx.ListDeliveries(ctx, filter)
		if err != nil {
			return err
		}
		out = rows
		return nil
	}); err != nil {
		return nil, "", err
	}
	return out, nextDeliveryCursor(filter.Page, out), nil
}

// RedeliverWebhook queues an existing delivery for another attempt against the
// same endpoint and the same event. The attempt itself happens on the next
// drain, after this transaction commits, never inside it.
func (l *Local) RedeliverWebhook(ctx context.Context, deliveryID string) error {
	actor, err := l.authorize(ctx, authz.ActionWebhookAdmin, authz.Resource{})
	if err != nil {
		return err
	}
	if strings.TrimSpace(deliveryID) == "" {
		return core.Invalid("delivery identifier is required")
	}
	return l.write(ctx, actor, func(m *mutation) error {
		existing, err := m.tx.GetDelivery(ctx, deliveryID)
		if err != nil {
			return err
		}
		if err := m.tx.MarkFailed(ctx, existing.ID, 0, "", m.now, false); err != nil {
			return err
		}
		requeued, err := m.tx.GetDelivery(ctx, existing.ID)
		if err != nil {
			return err
		}
		return m.Record(auditWebhookRedeliver, eventWebhookRedelivered, deliverySubject, existing.ID, "",
			existing, requeued, map[string]any{
				"endpoint_id": requeued.EndpointID,
				"event_seq":   requeued.EventSeq,
			})
	})
}

// PingWebhook queues one webhook.ping event to one active endpoint and answers
// the delivery as it stands once this process has drained. The event is
// appended and queued here rather than through the mutation's fan-out, which
// would also hand it to every other endpoint subscribed to it.
func (l *Local) PingWebhook(ctx context.Context, id string) (*core.WebhookDelivery, error) {
	actor, err := l.authorize(ctx, authz.ActionWebhookAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(id) == "" {
		return nil, core.Invalid("webhook identifier is required")
	}
	if l.hooks == HookOff {
		return nil, core.Precondition("webhook delivery is turned off in this process, so a ping would never be sent")
	}
	var d core.WebhookDelivery
	err = l.write(ctx, actor, func(m *mutation) error {
		endpoint, err := m.tx.GetWebhook(ctx, id)
		if err != nil {
			return err
		}
		if !endpoint.Active {
			return core.Precondition("webhook %q is inactive; turn it on to ping it", endpoint.ID)
		}
		payload := webhookPayload(*endpoint)
		payload["endpoint_id"] = endpoint.ID
		e := m.newEvent(core.EventWebhookPing, webhookSubject, endpoint.ID, "", payload)
		if err := outbox.Append(ctx, m.tx, l.ids, m.now, e); err != nil {
			return err
		}
		d = core.WebhookDelivery{EndpointID: endpoint.ID, EventSeq: e.Seq, Status: core.DeliveryPending}
		if err := m.tx.EnqueueDelivery(ctx, &d); err != nil {
			return err
		}
		m.queued++
		return m.Audit(auditWebhookPing, webhookSubject, endpoint.ID, nil, d)
	})
	if err != nil {
		return nil, err
	}
	var out *core.WebhookDelivery
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		out, err = tx.GetDelivery(ctx, d.ID)
		return err
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// hookQueue lists a tenant's endpoints once per transaction, since every event
// one mutation records fans out to the same set.
type hookQueue struct {
	store.Tx
	endpoints []core.WebhookEndpoint
	loaded    bool

	local  *Local
	sights map[string]*core.LevelCeilings
	modes  map[string]*core.Sight
}

// sightedQueue is the queue one event fans out through: the endpoints whose
// creator may see the event's task.
type sightedQueue struct {
	*hookQueue
	event core.Event
}

// ListWebhooks returns the endpoints this event may be sent to.
func (q sightedQueue) ListWebhooks(ctx context.Context) ([]core.WebhookEndpoint, error) {
	all, err := q.hookQueue.ListWebhooks(ctx)
	if err != nil || q.event.TaskID == "" || q.local == nil {
		return all, err
	}
	out := make([]core.WebhookEndpoint, 0, len(all))
	var facts map[string]core.SightFacts
	for _, ep := range all {
		hidden := false
		if q.event.Level.Rank() > 0 {
			if hidden, err = q.hides(ctx, ep.CreatedBy, q.event); err != nil {
				return nil, err
			}
		}
		if !hidden {
			sight, err := q.modeOf(ctx, ep.CreatedBy)
			if err != nil {
				return nil, err
			}
			if sight.Narrowed() && facts == nil {
				if facts, err = q.TaskFacts(ctx, []string{q.event.TaskID}); err != nil {
					return nil, err
				}
			}
			f, known := facts[q.event.TaskID]
			hidden = sight.Narrowed() && (!known || !sight.Admits(f))
		}
		if !hidden {
			out = append(out, ep)
		}
	}
	return out, nil
}

// modeOf is the sight the visibility mode of an endpoint's owner leaves it,
// nil for an endpoint with no owner and for an owner no mode narrows.
func (q *hookQueue) modeOf(ctx context.Context, ownerID string) (*core.Sight, error) {
	if ownerID == "" {
		return nil, nil
	}
	if sight, ok := q.modes[ownerID]; ok {
		return sight, nil
	}
	owner, err := q.GetActor(ctx, ownerID)
	var sight *core.Sight
	switch {
	case core.IsKind(err, core.KindNotFound):
	case err != nil:
		return nil, err
	default:
		if sight, _, err = q.local.sightIn(ctx, q.Tx, owner); err != nil {
			return nil, err
		}
	}
	if q.modes == nil {
		q.modes = map[string]*core.Sight{}
	}
	q.modes[ownerID] = sight
	return sight, nil
}

// hides reports whether the owner of an endpoint may not see the task an
// event is about. An endpoint with no recorded owner predates the record, so
// nobody's sight bounds it: while levels are on it is sent public tasks
// only, until a tenant admin gives it an owner.
func (q *hookQueue) hides(ctx context.Context, creatorID string, e core.Event) (bool, error) {
	if creatorID == "" {
		on, err := q.local.featureOn(ctx, q.Tx, core.FeatureTaskAccessLevels)
		if err != nil || !on {
			return false, err
		}
		return ownerlessSight.Hides(e.ProjectID, e.Level), nil
	}
	sight, ok := q.sights[creatorID]
	if !ok {
		creator, err := q.GetActor(ctx, creatorID)
		switch {
		case core.IsKind(err, core.KindNotFound):
			sight = &core.LevelCeilings{Default: core.LevelPublic}
		case err != nil:
			return false, err
		default:
			if sight, _, err = q.local.levelsIn(ctx, q.Tx, creator); err != nil {
				return false, err
			}
		}
		if q.sights == nil {
			q.sights = map[string]*core.LevelCeilings{}
		}
		q.sights[creatorID] = sight
	}
	return sight.Hides(e.ProjectID, e.Level), nil
}

// ownerlessSight is what an endpoint with no owner is sent while levels are
// on: public tasks only.
var ownerlessSight = &core.LevelCeilings{Default: core.LevelPublic}

// ListWebhooks returns this transaction's endpoints, reading them once.
func (q *hookQueue) ListWebhooks(ctx context.Context) ([]core.WebhookEndpoint, error) {
	if !q.loaded {
		endpoints, err := q.Tx.ListWebhooks(ctx)
		if err != nil {
			return nil, err
		}
		q.endpoints, q.loaded = endpoints, true
	}
	return q.endpoints, nil
}

// HookModeOf adapts a parsed webhook drain mode to the service's hook mode.
func HookModeOf(m webhook.Mode) HookMode { return HookMode(m) }

// drainMode maps a configured hook mode onto the dispatcher's drain mode.
func (m HookMode) drainMode() webhook.Mode { return webhook.Mode(m) }

// drainHooks attempts the deliveries the committed transaction just queued,
// when this process is the one configured to deliver them. A drain failure is
// dropped rather than returned: the mutation is already committed and the
// deliveries stay queued for the next pass.
func (l *Local) drainHooks(ctx context.Context, scope core.TenantScope, queued int) {
	if queued == 0 || !l.hooks.drainMode().DrainsInline() {
		return
	}
	d := webhook.NewDispatcher(l.store, scope, l.clock,
		webhook.WithInterval(0), webhook.WithGuard(l.webhookGuard()), webhook.WithPublicURL(l.publicURL))
	defer d.Stop()
	_, _ = d.DrainFor(ctx, l.hooks.drainMode(), webhook.DefaultBound())
}
