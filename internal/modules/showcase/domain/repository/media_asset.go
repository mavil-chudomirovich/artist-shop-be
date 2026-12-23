package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/model"
)

// MediaAssetRepository persists reusable showcase image metadata.
type MediaAssetRepository interface {
	Create(context.Context, model.MediaAsset) (model.MediaAsset, error)
	List(context.Context, int, int, string) (model.MediaAssetPage, error)
	Archive(context.Context, uuid.UUID) error
}
