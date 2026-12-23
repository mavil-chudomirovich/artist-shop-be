package postgres

import (
	"context"
	"strings"

	"github.com/google/uuid"
	domainerror "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/error"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/model"
)

// Create stores one reusable image reference and returns its database identity.
func (r Repository) Create(ctx context.Context, asset model.MediaAsset) (model.MediaAsset, error) {
	err := r.Pool.QueryRow(ctx, `
		INSERT INTO showcase_media_assets (public_id,url,original_name,width,height)
		VALUES ($1,$2,$3,$4,$5)
		ON CONFLICT (url) DO UPDATE SET
			public_id=COALESCE(EXCLUDED.public_id,showcase_media_assets.public_id),
			original_name=EXCLUDED.original_name,
			width=EXCLUDED.width,
			height=EXCLUDED.height,
			archived_at=NULL
		RETURNING id,COALESCE(public_id,''),url,original_name,width,height,created_at,archived_at`,
		nullIfEmpty(asset.PublicID), asset.URL, asset.OriginalName, asset.Width, asset.Height,
	).Scan(&asset.ID, &asset.PublicID, &asset.URL, &asset.OriginalName, &asset.Width, &asset.Height, &asset.CreatedAt, &asset.ArchivedAt)
	return asset, err
}

// List returns active assets newest first with an optional filename search.
func (r Repository) List(ctx context.Context, page, pageSize int, search string) (model.MediaAssetPage, error) {
	result := model.MediaAssetPage{Items: []model.MediaAsset{}, Page: page, PageSize: pageSize}
	pattern := "%" + escapeLike(strings.ToLower(search)) + "%"
	if err := r.Pool.QueryRow(ctx, `
		SELECT count(*) FROM showcase_media_assets
		WHERE archived_at IS NULL AND ($1='' OR lower(original_name) LIKE $2)`, search, pattern).Scan(&result.Total); err != nil {
		return result, err
	}
	rows, err := r.Pool.Query(ctx, `
		SELECT id,COALESCE(public_id,''),url,original_name,width,height,created_at,archived_at
		FROM showcase_media_assets
		WHERE archived_at IS NULL AND ($1='' OR lower(original_name) LIKE $2)
		ORDER BY created_at DESC,id DESC
		LIMIT $3 OFFSET $4`, search, pattern, pageSize, (page-1)*pageSize)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		var asset model.MediaAsset
		if err = rows.Scan(&asset.ID, &asset.PublicID, &asset.URL, &asset.OriginalName, &asset.Width, &asset.Height, &asset.CreatedAt, &asset.ArchivedAt); err != nil {
			return result, err
		}
		result.Items = append(result.Items, asset)
	}
	return result, rows.Err()
}

// Archive hides an asset from the library without deleting the Cloudinary file.
func (r Repository) Archive(ctx context.Context, id uuid.UUID) error {
	command, err := r.Pool.Exec(ctx, `UPDATE showcase_media_assets SET archived_at=now() WHERE id=$1 AND archived_at IS NULL`, id)
	if err != nil {
		return err
	}
	if command.RowsAffected() == 0 {
		return domainerror.ErrMediaAssetNotFound
	}
	return nil
}

// escapeLike neutralizes LIKE wildcards so a filename search matches literally.
func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
