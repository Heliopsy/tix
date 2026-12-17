// SPDX-License-Identifier: AGPL-3.0-or-later

package client

import (
	"context"
	"io"
	"net/http"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// SetActorAvatar uploads an actor's picture.
func (c *Client) SetActorAvatar(ctx context.Context, actor string, file core.AvatarFile) (*core.Actor, error) {
	return call[core.Actor](ctx, c, http.MethodPut, routePath(wire.RouteActorAvatar, "id", actorRef(actor)), nil, file)
}

// RemoveActorAvatar removes an actor's picture.
func (c *Client) RemoveActorAvatar(ctx context.Context, actor string) error {
	return callVoid(ctx, c, http.MethodDelete, routePath(wire.RouteActorAvatar, "id", actorRef(actor)), nil, nil)
}

// GetActorAvatar fetches an actor's picture.
func (c *Client) GetActorAvatar(ctx context.Context, actor string) (*core.AvatarImage, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()
	req, err := c.newRequest(ctx, http.MethodGet, routePath(wire.RouteActorAvatar, "id", actorRef(actor)), nil, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(wire.HeaderAccept, "image/*, "+wire.ContentJSON)
	resp, err := c.send(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, core.MaxAvatarBytes+1))
	if err != nil {
		return nil, core.Internal("reading the picture of actor %q: %v", actor, err).Wrap(err)
	}
	return &core.AvatarImage{
		ContentType: resp.Header.Get(wire.HeaderContentType),
		Digest:      strings.Trim(resp.Header.Get("ETag"), `"`),
		Data:        data,
	}, nil
}

// actorRef renders an actor reference for a URL, the empty one, which means
// the caller, as wire.ActorSelf.
func actorRef(ref string) string {
	if strings.TrimSpace(ref) == "" {
		return wire.ActorSelf
	}
	return ref
}
