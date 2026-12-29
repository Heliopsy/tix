// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"

	"github.com/heliopsy/tix/internal/core"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

var featureColumns = []string{
	"tenant_features.name", "tenant_features.enabled", "tenant_features.updated_by", "tenant_features.updated_at",
}

func scanFeatureOverride(s scanner) (core.FeatureOverride, error) {
	var (
		o       core.FeatureOverride
		name    string
		updated sql.NullString
		enabled int64
	)
	if err := s.Scan(&name, &enabled, &o.UpdatedBy, &updated); err != nil {
		return core.FeatureOverride{}, mapErr(err, "scanning feature override")
	}
	o.Name, o.Enabled = core.Feature(name), sqlb.Bool(enabled)
	var err error
	if o.UpdatedAt, err = sqlb.ScanTime(updated); err != nil {
		return core.FeatureOverride{}, err
	}
	return o, nil
}

// ListFeatureOverrides returns the tenant's feature flag overrides by name.
// The list is bounded by the flags the code has ever declared, so it is read
// whole rather than paged.
func (t *tx) ListFeatureOverrides(ctx context.Context) ([]core.FeatureOverride, error) {
	b := t.builder("tenant_features").Select(featureColumns...).
		OrderBy("tenant_features.name", core.Ascending)
	rows, err := t.query(ctx, b, "listing feature overrides")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []core.FeatureOverride{}
	for rows.Next() {
		o, err := scanFeatureOverride(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, mapRowsErr(rows, "listing feature overrides")
}

// PutFeatureOverride creates or replaces the tenant's override of a flag. It
// reads before it writes rather than swallowing a conflict, because on
// PostgreSQL a failed insert aborts the transaction the audit entry is in.
func (t *tx) PutFeatureOverride(ctx context.Context, o *core.FeatureOverride) error {
	o.UpdatedAt = t.store.clock.Now()
	n, err := t.count(ctx, t.featureRow(o.Name), "reading feature override %q", o.Name)
	if err != nil {
		return err
	}
	if n > 0 {
		b := t.featureRow(o.Name).
			Set("enabled", sqlb.BoolInt(o.Enabled)).
			Set("updated_by", o.UpdatedBy).
			Set("updated_at", sqlb.TimeText(o.UpdatedAt))
		_, err := t.execUpdate(ctx, b, "updating feature override %q", o.Name)
		return err
	}
	ins := t.insert("tenant_features").
		Set("name", string(o.Name)).
		Set("enabled", sqlb.BoolInt(o.Enabled)).
		Set("updated_by", o.UpdatedBy).
		Set("updated_at", sqlb.TimeText(o.UpdatedAt))
	_, err = t.execInsert(ctx, ins, "storing feature override %q", o.Name)
	return err
}

// DeleteFeatureOverride removes the tenant's override of a flag.
func (t *tx) DeleteFeatureOverride(ctx context.Context, name core.Feature) (bool, error) {
	n, err := t.execDelete(ctx, t.featureRow(name), "removing feature override %q", name)
	return n > 0, err
}

func (t *tx) featureRow(name core.Feature) *sqlb.Builder {
	return t.builder("tenant_features").Where("tenant_features.name = ?", string(name))
}
