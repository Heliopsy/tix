// SPDX-License-Identifier: AGPL-3.0-or-later

package client

import (
	"context"
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// SignUp creates one's own account on the server.
func (c *Client) SignUp(ctx context.Context, in core.SignUpInput) (*core.SignUpReceipt, error) {
	return call[core.SignUpReceipt](ctx, c, http.MethodPost, wire.RouteSignUp, nil, in)
}
