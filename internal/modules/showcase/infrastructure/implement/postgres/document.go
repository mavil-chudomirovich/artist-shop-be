// Package postgres persists showcase documents and reusable media assets in PostgreSQL.
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	domainerror "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/error"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/model"
)

// Repository implements the showcase repositories on a pgx pool.
type Repository struct{ Pool *pgxpool.Pool }

// Public reads the published snapshot.
func (r Repository) Public(ctx context.Context) (model.Snapshot, error) {
	var s model.Snapshot
	err := r.Pool.QueryRow(ctx, `SELECT published,published_version FROM showcase_documents WHERE id=1`).Scan(&s.Document, &s.Version)
	return s, err
}

// Draft reads the editable draft snapshot.
func (r Repository) Draft(ctx context.Context) (model.Snapshot, error) {
	var s model.Snapshot
	err := r.Pool.QueryRow(ctx, `SELECT draft,draft_version FROM showcase_documents WHERE id=1`).Scan(&s.Document, &s.Version)
	return s, err
}

// Save replaces the draft when the supplied version matches and bumps the draft version.
func (r Repository) Save(ctx context.Context, data []byte, version int64) (model.Snapshot, error) {
	var s model.Snapshot
	err := r.Pool.QueryRow(ctx, `UPDATE showcase_documents SET draft=$1,draft_version=draft_version+1,updated_at=now() WHERE id=1 AND draft_version=$2 RETURNING draft,draft_version`, data, version).Scan(&s.Document, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, domainerror.ErrConflict
	}
	return s, err
}

// Publish copies the draft to the published snapshot when the supplied version matches.
func (r Repository) Publish(ctx context.Context, version int64) (model.Snapshot, error) {
	var s model.Snapshot
	err := r.Pool.QueryRow(ctx, `UPDATE showcase_documents SET published=draft,published_version=draft_version,published_at=now() WHERE id=1 AND draft_version=$1 RETURNING published,published_version`, version).Scan(&s.Document, &s.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return s, domainerror.ErrConflict
	}
	return s, err
}
