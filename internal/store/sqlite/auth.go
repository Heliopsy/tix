// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/id"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

var actorColumns = []string{"id", "tenant_id", "kind", "handle", "display_name", "user_id", "disabled_at", "avatar_image", "owner_id"}

func scanActor(s scanner) (core.Actor, error) {
	var (
		a        core.Actor
		userID   sql.NullString
		owner    sql.NullString
		disabled sql.NullString
	)
	if err := s.Scan(&a.ID, &a.TenantID, &a.Kind, &a.Handle, &a.DisplayName, &userID, &disabled, &a.AvatarImage, &owner); err != nil {
		return core.Actor{}, mapErr(err, "scanning actor")
	}
	a.UserID = userID.String
	a.OwnerID = owner.String
	var err error
	if a.DisabledAt, err = sqlb.ScanNullTime(disabled); err != nil {
		return core.Actor{}, err
	}
	return a, nil
}

// CreateActor inserts an actor into this tenant.
func (t *tx) CreateActor(ctx context.Context, a *core.Actor) error {
	if a.ID == "" {
		a.ID = id.New()
	}
	a.TenantID = t.scope.TenantID
	ins := t.insert("actors").
		Set("id", a.ID).
		Set("kind", string(a.Kind)).
		Set("handle", a.Handle).
		Set("display_name", a.DisplayName).
		Set("user_id", sqlb.NullText(a.UserID)).
		Set("created_at", t.now())
	if a.OwnerID != "" {
		// Left out when unset so the insert also runs against a schema from
		// before owners, as the migration tests rewind to.
		ins = ins.Set("owner_id", a.OwnerID)
	}
	_, err := t.execInsert(ctx, ins, "creating actor %q", a.Handle)
	return err
}

// SetActorOwner writes the person who owns an agent, or clears it.
func (t *tx) SetActorOwner(ctx context.Context, actorID, ownerID string) error {
	b := t.builder("actors").
		Where("id = ?", actorID).
		Set("owner_id", sqlb.NullText(ownerID))
	n, err := t.execUpdate(ctx, b, "setting the owner of actor %q", actorID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("actor %q", actorID)
	}
	return nil
}

// SetActorHandle writes an actor's handle.
func (t *tx) SetActorHandle(ctx context.Context, actorID, handle string) error {
	b := t.builder("actors").
		Where("id = ?", actorID).
		Set("handle", handle)
	n, err := t.execUpdate(ctx, b, "renaming actor %q", actorID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("actor %q", actorID)
	}
	return nil
}

// CountOwnedAgents counts the agents a person owns, disabled ones included.
func (t *tx) CountOwnedAgents(ctx context.Context, ownerID string) (int, error) {
	return t.count(ctx, t.builder("actors").Where("owner_id = ?", ownerID).Where("kind = ?", string(core.ActorAgent)),
		"counting the agents of %q", ownerID)
}

// GetActor returns an actor by identifier.
func (t *tx) GetActor(ctx context.Context, actorID string) (*core.Actor, error) {
	return t.actorWhere(ctx, "id = ?", actorID, "actor %q", actorID)
}

// UpdateActor writes an actor's display name and disabled state.
func (t *tx) UpdateActor(ctx context.Context, a *core.Actor) error {
	b := t.builder("actors").
		Where("id = ?", a.ID).
		Set("display_name", a.DisplayName).
		Set("disabled_at", sqlb.NullTimeText(a.DisabledAt))
	n, err := t.execUpdate(ctx, b, "updating actor %q", a.ID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("actor %q", a.ID)
	}
	return nil
}

// GetActorByUser returns this tenant's actor for an account.
func (t *tx) GetActorByUser(ctx context.Context, userID string) (*core.Actor, error) {
	return t.actorWhere(ctx, "user_id = ?", userID, "actor for user %q", userID)
}

// GetActorByHandle returns an actor by its tenant-unique handle.
func (t *tx) GetActorByHandle(ctx context.Context, handle string) (*core.Actor, error) {
	return t.actorWhere(ctx, "handle = ?", handle, "actor %q", handle)
}

func (t *tx) actorWhere(ctx context.Context, cond string, arg any, what string, whatArgs ...any) (*core.Actor, error) {
	b := t.builder("actors").Select(actorColumns...).Where(cond, arg).Limit(1)
	q, args := b.SelectQuery()
	a, err := scanActor(t.ex.QueryRowContext(ctx, q, args...))
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound(what, whatArgs...)
		}
		return nil, err
	}
	return &a, nil
}

// ListActors returns this tenant's actors, keyset paginated.
func (t *tx) ListActors(ctx context.Context, page core.Page) ([]core.Actor, error) {
	spec, err := resolvePage(page, "created_at", map[string]string{
		"created_at": "created_at",
		"handle":     "handle",
	})
	if err != nil {
		return nil, err
	}
	b := spec.apply(t.builder("actors").Select(actorColumns...), "id")
	rows, err := t.query(ctx, b, "listing actors")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []core.Actor{}
	for rows.Next() {
		v, err := scanActor(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, mapRowsErr(rows, "listing actors")
}

var userColumns = []string{
	"id", "email", "display_name", "created_at", "updated_at", "disabled_at",
	"global_admin", "require_password_change",
}

func scanUser(s scanner) (core.User, error) {
	var (
		u        core.User
		created  sql.NullString
		updated  sql.NullString
		disabled sql.NullString
		change   int64
	)
	if err := s.Scan(&u.ID, &u.Email, &u.DisplayName, &created, &updated, &disabled,
		&u.GlobalAdmin, &change); err != nil {
		return core.User{}, mapErr(err, "scanning user")
	}
	u.RequirePasswordChange = sqlb.Bool(change)
	var err error
	if u.CreatedAt, err = sqlb.ScanTime(created); err != nil {
		return core.User{}, err
	}
	if u.UpdatedAt, err = sqlb.ScanTime(updated); err != nil {
		return core.User{}, err
	}
	if u.DisabledAt, err = sqlb.ScanNullTime(disabled); err != nil {
		return core.User{}, err
	}
	return u, nil
}

// CreateUser inserts a user. Users are global, not tenant-owned.
func (t *tx) CreateUser(ctx context.Context, u *core.User, passwordHash string) error {
	if u.ID == "" {
		u.ID = id.New()
	}
	now := t.store.clock.Now()
	if u.CreatedAt.IsZero() {
		u.CreatedAt = now
	}
	u.UpdatedAt = now

	ins := t.insert("users").
		Set("id", u.ID).
		Set("email", u.Email).
		Set("password_hash", passwordHash).
		Set("display_name", u.DisplayName).
		Set("created_at", sqlb.TimeText(u.CreatedAt)).
		Set("updated_at", sqlb.TimeText(u.UpdatedAt)).
		Set("disabled_at", sqlb.NullTimeText(u.DisabledAt)).
		Set("require_password_change", sqlb.BoolInt(u.RequirePasswordChange))
	_, err := t.execInsert(ctx, ins, "creating user %q", u.Email)
	return err
}

// GetUser returns a user by identifier.
func (t *tx) GetUser(ctx context.Context, userID string) (*core.User, error) {
	b := t.builder("users").Select(userColumns...).Where("id = ?", userID).Limit(1)
	q, args := b.SelectQuery()
	u, err := scanUser(t.ex.QueryRowContext(ctx, q, args...))
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("user %q", userID)
		}
		return nil, err
	}
	return &u, nil
}

// GetUserByEmail returns a user and the stored password hash.
func (t *tx) GetUserByEmail(ctx context.Context, email string) (*core.User, string, error) {
	cols := append(append([]string{}, userColumns...), "password_hash")
	b := t.builder("users").Select(cols...).Where("email = ?", email).Limit(1)
	q, args := b.SelectQuery()

	var (
		u        core.User
		created  sql.NullString
		updated  sql.NullString
		disabled sql.NullString
		change   int64
		hash     string
	)
	err := t.ex.QueryRowContext(ctx, q, args...).Scan(&u.ID, &u.Email, &u.DisplayName,
		&created, &updated, &disabled, &u.GlobalAdmin, &change, &hash)
	u.RequirePasswordChange = sqlb.Bool(change)
	if err != nil {
		if mapped := mapErr(err, "reading user %q", email); core.IsKind(mapped, core.KindNotFound) {
			return nil, "", core.NotFound("user %q", email)
		}
		return nil, "", mapErr(err, "reading user %q", email)
	}
	if u.CreatedAt, err = sqlb.ScanTime(created); err != nil {
		return nil, "", err
	}
	if u.UpdatedAt, err = sqlb.ScanTime(updated); err != nil {
		return nil, "", err
	}
	if u.DisabledAt, err = sqlb.ScanNullTime(disabled); err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}

// ListUsers returns users, keyset paginated.
func (t *tx) ListUsers(ctx context.Context, page core.Page) ([]core.User, error) {
	spec, err := resolvePage(page, "created_at", map[string]string{
		"created_at": "created_at",
		"email":      "email",
	})
	if err != nil {
		return nil, err
	}
	b := spec.apply(t.builder("users").Select(userColumns...), "id")
	rows, err := t.query(ctx, b, "listing users")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []core.User{}
	for rows.Next() {
		v, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, mapRowsErr(rows, "listing users")
}

// UpdateUser writes a user's mutable fields, replacing the password hash when given.
func (t *tx) UpdateUser(ctx context.Context, u *core.User, passwordHash string) error {
	u.UpdatedAt = t.store.clock.Now()
	b := t.builder("users").
		Where("id = ?", u.ID).
		Set("email", u.Email).
		Set("display_name", u.DisplayName).
		Set("updated_at", sqlb.TimeText(u.UpdatedAt)).
		Set("disabled_at", sqlb.NullTimeText(u.DisabledAt)).
		Set("require_password_change", sqlb.BoolInt(u.RequirePasswordChange))
	if passwordHash != "" {
		b.Set("password_hash", passwordHash)
	}
	n, err := t.execUpdate(ctx, b, "updating user %q", u.ID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("user %q", u.ID)
	}
	return nil
}

// SetUserGlobalAdmin grants or revokes global admin. It is its own write
// rather than a field of UpdateUser, so no path that rewrites a user from an
// older snapshot can grant or revoke it by accident.
func (t *tx) SetUserGlobalAdmin(ctx context.Context, userID string, on bool) error {
	b := t.builder("users").
		Where("id = ?", userID).
		Set("global_admin", sqlb.BoolInt(on)).
		Set("updated_at", sqlb.TimeText(t.store.clock.Now()))
	n, err := t.execUpdate(ctx, b, "setting global admin on user %q", userID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("user %q", userID)
	}
	return nil
}

// DeleteUser removes a user.
func (t *tx) DeleteUser(ctx context.Context, userID string) error {
	b := t.builder("users").Where("id = ?", userID)
	n, err := t.execDelete(ctx, b, "deleting user %q", userID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("user %q", userID)
	}
	return nil
}

// CreateSession stores a session token hash for an actor.
func (t *tx) CreateSession(ctx context.Context, actorID, tokenHash string, expiresAt time.Time,
	origin core.SessionOrigin,
) error {
	if origin.Method == "" {
		origin.Method = core.LoginMethodPassword
	}
	ins := t.insert("sessions").
		Set("id", id.New()).
		Set("actor_id", actorID).
		Set("token_hash", tokenHash).
		Set("created_at", t.signedIn(origin.SignedInAt)).
		Set("expires_at", sqlb.TimeText(expiresAt)).
		Set("method", origin.Method).
		Set("user_agent", origin.UserAgent).
		Set("second_factor", sqlb.BoolInt(origin.SecondFactor)).
		Set("remembered", sqlb.BoolInt(origin.Remembered))
	_, err := t.execInsert(ctx, ins, "creating session for actor %q", actorID)
	return err
}

// GetSessionByHash returns the actor and expiry behind a session token hash.
func (t *tx) GetSessionByHash(ctx context.Context, tokenHash string) (string, time.Time, error) {
	b := t.builder("sessions").
		Select("actor_id", "expires_at").
		Where("token_hash = ?", tokenHash).
		Limit(1)
	q, args := b.SelectQuery()

	var (
		actorID string
		expires sql.NullString
	)
	if err := t.ex.QueryRowContext(ctx, q, args...).Scan(&actorID, &expires); err != nil {
		if mapped := mapErr(err, "reading session"); core.IsKind(mapped, core.KindNotFound) {
			return "", time.Time{}, core.NotFound("session not found")
		}
		return "", time.Time{}, mapErr(err, "reading session")
	}
	at, err := sqlb.ScanTime(expires)
	if err != nil {
		return "", time.Time{}, err
	}
	return actorID, at, nil
}

// GetSessionOrigin returns how the session behind a hash was minted.
func (t *tx) GetSessionOrigin(ctx context.Context, tokenHash string) (core.SessionOrigin, error) {
	b := t.builder("sessions").
		Select("method", "second_factor", "remembered", "created_at").
		Where("token_hash = ?", tokenHash).
		Limit(1)
	q, args := b.SelectQuery()
	var (
		out     core.SessionOrigin
		factor  int64
		kept    int64
		created sql.NullString
	)
	if err := t.ex.QueryRowContext(ctx, q, args...).Scan(&out.Method, &factor, &kept, &created); err != nil {
		if mapped := mapErr(err, "reading session"); core.IsKind(mapped, core.KindNotFound) {
			return core.SessionOrigin{}, core.NotFound("session not found")
		}
		return core.SessionOrigin{}, mapErr(err, "reading session")
	}
	out.SecondFactor, out.Remembered = factor != 0, kept != 0
	var err error
	out.SignedInAt, err = sqlb.ScanTime(created)
	return out, err
}

// signedIn is the created_at a session is stored with: at, or now when zero.
func (t *tx) signedIn(at time.Time) string {
	if at.IsZero() {
		return t.now()
	}
	return sqlb.TimeText(at)
}

var sessionColumns = []string{"id", "created_at", "expires_at", "method", "second_factor", "user_agent", "token_hash",
	"remembered"}

func scanSession(s scanner) (store.SessionRecord, error) {
	var (
		r       store.SessionRecord
		created sql.NullString
		expires sql.NullString
		factor  int64
		kept    int64
	)
	if err := s.Scan(&r.ID, &created, &expires, &r.Method, &factor, &r.UserAgent, &r.TokenHash, &kept); err != nil {
		return store.SessionRecord{}, mapErr(err, "scanning session")
	}
	var err error
	if r.CreatedAt, err = sqlb.ScanTime(created); err != nil {
		return store.SessionRecord{}, err
	}
	if r.ExpiresAt, err = sqlb.ScanTime(expires); err != nil {
		return store.SessionRecord{}, err
	}
	r.SecondFactor, r.Remembered = factor != 0, kept != 0
	return r, nil
}

// ListActorSessions returns a page of an actor's sessions that expire after now.
func (t *tx) ListActorSessions(ctx context.Context, actorID string, now time.Time, page core.Page,
) ([]store.SessionRecord, error) {
	spec, err := resolvePage(page, core.SortCreatedAt, map[string]string{core.SortCreatedAt: "created_at"})
	if err != nil {
		return nil, err
	}
	b := t.builder("sessions").Select(sessionColumns...).
		Where("actor_id = ?", actorID).
		Where("expires_at > ?", sqlb.TimeText(now))
	rows, err := t.query(ctx, spec.apply(b, "id"), "listing sessions of actor %q", actorID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []store.SessionRecord{}
	for rows.Next() {
		r, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, mapRowsErr(rows, "listing sessions")
}

// DeleteActorSession removes one of an actor's sessions by identifier.
func (t *tx) DeleteActorSession(ctx context.Context, actorID, sessionID string) error {
	b := t.builder("sessions").Where("id = ?", sessionID).Where("actor_id = ?", actorID)
	n, err := t.execDelete(ctx, b, "deleting session %q", sessionID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("session %q", sessionID)
	}
	return nil
}

// DeleteSession removes one session.
func (t *tx) DeleteSession(ctx context.Context, tokenHash string) error {
	b := t.builder("sessions").Where("token_hash = ?", tokenHash)
	n, err := t.execDelete(ctx, b, "deleting session")
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("session not found")
	}
	return nil
}

// DeleteExpiredSessions removes sessions that have passed their expiry.
func (t *tx) DeleteExpiredSessions(ctx context.Context, now time.Time) (int64, error) {
	b := t.builder("sessions").Where("expires_at <= ?", sqlb.TimeText(now))
	return t.execDelete(ctx, b, "deleting expired sessions")
}

var tokenColumns = []string{
	"id", "tenant_id", "actor_id", "name", "scopes", "project_id",
	"created_at", "expires_at", "last_used_at", "revoked_at", "require_claim", "issued_by",
	"ceiling", "visibility",
}

func scanToken(s scanner) (core.APIToken, error) {
	var ceiling int
	var visibility string
	var (
		tk       core.APIToken
		scopes   string
		project  sql.NullString
		created  sql.NullString
		expires  sql.NullString
		lastUsed sql.NullString
		revoked  sql.NullString
		claim    int64
		issuer   sql.NullString
	)
	if err := s.Scan(&tk.ID, &tk.TenantID, &tk.ActorID, &tk.Name, &scopes, &project,
		&created, &expires, &lastUsed, &revoked, &claim, &issuer, &ceiling, &visibility); err != nil {
		return core.APIToken{}, mapErr(err, "scanning api token")
	}
	tk.Ceiling = sqlb.CeilingOf(ceiling)
	tk.Visibility = core.VisibilityMode(visibility)
	tk.RequireClaim = claim != 0
	tk.ProjectID = sqlb.Text(project)
	tk.IssuedBy = sqlb.Text(issuer)
	if err := sqlb.ParseJSON(scopes, &tk.Scopes); err != nil {
		return core.APIToken{}, core.Internal("decoding scopes of token %q", tk.ID).Wrap(err)
	}
	var err error
	if tk.CreatedAt, err = sqlb.ScanTime(created); err != nil {
		return core.APIToken{}, err
	}
	if tk.ExpiresAt, err = sqlb.ScanNullTime(expires); err != nil {
		return core.APIToken{}, err
	}
	if tk.LastUsedAt, err = sqlb.ScanNullTime(lastUsed); err != nil {
		return core.APIToken{}, err
	}
	if tk.RevokedAt, err = sqlb.ScanNullTime(revoked); err != nil {
		return core.APIToken{}, err
	}
	return tk, nil
}

// CreateToken stores an API token's metadata and its hash.
func (t *tx) CreateToken(ctx context.Context, tk *core.APIToken, tokenHash string) error {
	if tk.ID == "" {
		tk.ID = id.New()
	}
	tk.TenantID = t.scope.TenantID
	if tk.CreatedAt.IsZero() {
		tk.CreatedAt = t.store.clock.Now()
	}
	scopes, err := sqlb.JSONText(tk.Scopes, "[]")
	if err != nil {
		return core.Internal("encoding scopes of token %q", tk.Name).Wrap(err)
	}
	ins := t.insert("api_tokens").
		Set("id", tk.ID).
		Set("actor_id", tk.ActorID).
		Set("name", tk.Name).
		Set("token_hash", tokenHash).
		Set("scopes", scopes).
		Set("project_id", sqlb.NullText(tk.ProjectID)).
		Set("created_at", sqlb.TimeText(tk.CreatedAt)).
		Set("expires_at", sqlb.NullTimeText(tk.ExpiresAt)).
		Set("last_used_at", sqlb.NullTimeText(tk.LastUsedAt)).
		Set("revoked_at", sqlb.NullTimeText(tk.RevokedAt)).
		Set("require_claim", sqlb.BoolInt(tk.RequireClaim)).
		Set("issued_by", sqlb.NullText(tk.IssuedBy)).
		Set("ceiling", sqlb.CeilingRank(tk.Ceiling)).
		Set("visibility", storedMode(tk.Visibility))
	_, err = t.execInsert(ctx, ins, "creating api token %q", tk.Name)
	return err
}

// GetTokenByHash returns the token behind a hash.
func (t *tx) GetTokenByHash(ctx context.Context, tokenHash string) (*core.APIToken, error) {
	b := t.builder("api_tokens").Select(tokenColumns...).Where("token_hash = ?", tokenHash).Limit(1)
	q, args := b.SelectQuery()
	tk, err := scanToken(t.ex.QueryRowContext(ctx, q, args...))
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("api token not found")
		}
		return nil, err
	}
	return &tk, nil
}

// GetToken returns one token of this tenant by identifier.
func (t *tx) GetToken(ctx context.Context, id string) (*core.APIToken, error) {
	b := t.builder("api_tokens").Select(tokenColumns...).Where("id = ?", id).Limit(1)
	q, args := b.SelectQuery()
	tk, err := scanToken(t.ex.QueryRowContext(ctx, q, args...))
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("api token %q", id)
		}
		return nil, err
	}
	return &tk, nil
}

// ListLiveTokensByName returns the unrevoked tokens of this tenant carrying a
// name, at most one per actor.
func (t *tx) ListLiveTokensByName(ctx context.Context, name string) ([]core.APIToken, error) {
	b := t.builder("api_tokens").Select(tokenColumns...).
		Where("name = ?", name).
		Where("revoked_at IS NULL").
		OrderBy("id", core.Ascending)
	rows, err := t.query(ctx, b, "finding api tokens named %q", name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []core.APIToken{}
	for rows.Next() {
		v, err := scanToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, mapRowsErr(rows, "finding api tokens")
}

// ListTokens returns an actor's tokens.
func (t *tx) ListTokens(ctx context.Context, actorID string) ([]core.APIToken, error) {
	b := t.builder("api_tokens").
		Select(tokenColumns...).
		Where("actor_id = ?", actorID).
		OrderBy("created_at", core.Ascending).
		OrderBy("id", core.Ascending)
	rows, err := t.query(ctx, b, "listing api tokens")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []core.APIToken{}
	for rows.Next() {
		v, err := scanToken(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, mapRowsErr(rows, "listing api tokens")
}

// TokenNameInUse reports whether an unrevoked token of the actor already
// carries the given name.
func (t *tx) TokenNameInUse(ctx context.Context, actorID, name string) (bool, error) {
	b := t.builder("api_tokens").
		Where("actor_id = ?", actorID).
		Where("name = ?", name).
		Where("revoked_at IS NULL")
	n, err := t.count(ctx, b, "checking the name of api token %q", name)
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

// RevokeToken marks a token unusable from the given instant.
func (t *tx) RevokeToken(ctx context.Context, tokenID string, at time.Time) error {
	b := t.builder("api_tokens").
		Where("id = ?", tokenID).
		Set("revoked_at", sqlb.TimeText(at))
	n, err := t.execUpdate(ctx, b, "revoking api token %q", tokenID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("api token %q", tokenID)
	}
	return nil
}

// TouchToken records the last time a token authenticated.
func (t *tx) TouchToken(ctx context.Context, tokenID string, at time.Time) error {
	b := t.builder("api_tokens").
		Where("id = ?", tokenID).
		Set("last_used_at", sqlb.TimeText(at))
	n, err := t.execUpdate(ctx, b, "touching api token %q", tokenID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("api token %q", tokenID)
	}
	return nil
}

// DeleteActorSessions ends every session an actor holds.
func (t *tx) DeleteActorSessions(ctx context.Context, actorID string) (int64, error) {
	if strings.TrimSpace(actorID) == "" {
		return 0, core.Invalid("actor id must not be empty")
	}
	b := t.builder("sessions").Where("actor_id = ?", actorID)
	return t.execDelete(ctx, b, "deleting sessions for actor %q", actorID)
}

// RevokeActorTokens revokes every token an actor holds that is not already
// revoked, a rotated one still inside its grace window included.
func (t *tx) RevokeActorTokens(ctx context.Context, actorID string, at time.Time) (int64, error) {
	if strings.TrimSpace(actorID) == "" {
		return 0, core.Invalid("actor id must not be empty")
	}
	b := t.builder("api_tokens").
		Where("actor_id = ?", actorID).
		Where("(revoked_at IS NULL OR revoked_at > ?)", sqlb.TimeText(at)).
		Set("revoked_at", sqlb.TimeText(at))
	return t.execUpdate(ctx, b, "revoking tokens for actor %q", actorID)
}

// GetSessionLastSeen returns when the session behind a hash last
// authenticated a request, or when it signed in if it has not since.
func (t *tx) GetSessionLastSeen(ctx context.Context, tokenHash string) (time.Time, error) {
	b := t.builder("sessions").
		Select("created_at", "last_seen_at").
		Where("token_hash = ?", tokenHash).
		Limit(1)
	q, args := b.SelectQuery()
	var created, seen sql.NullString
	if err := t.ex.QueryRowContext(ctx, q, args...).Scan(&created, &seen); err != nil {
		if mapped := mapErr(err, "reading session"); core.IsKind(mapped, core.KindNotFound) {
			return time.Time{}, core.NotFound("session not found")
		}
		return time.Time{}, mapErr(err, "reading session")
	}
	if seen.Valid && seen.String != "" {
		return sqlb.ScanTime(seen)
	}
	return sqlb.ScanTime(created)
}

// TouchSession records that the session behind a hash authenticated a
// request, and the expiry that use renewed it to when expiresAt is not zero.
func (t *tx) TouchSession(ctx context.Context, tokenHash string, at, expiresAt time.Time) error {
	b := t.builder("sessions").
		Where("token_hash = ?", tokenHash).
		Set("last_seen_at", sqlb.TimeText(at))
	if !expiresAt.IsZero() {
		b = b.Set("expires_at", sqlb.TimeText(expiresAt))
	}
	n, err := t.execUpdate(ctx, b, "touching session")
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("session not found")
	}
	return nil
}
