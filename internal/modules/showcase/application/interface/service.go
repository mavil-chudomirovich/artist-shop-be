// Package appinterface declares the showcase use-case contract consumed by HTTP handlers.
package appinterface

import (
	"context"

	"github.com/google/uuid"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/model"
)

// Service is the showcase use-case surface.
type Service interface {
	Public(context.Context) (model.Snapshot, error)
	Draft(context.Context) (model.Snapshot, error)
	Save(context.Context, []byte, int64) (model.Snapshot, error)
	Publish(context.Context, int64) (model.Snapshot, error)
	UploadImage(context.Context, []byte, string) (model.MediaAsset, error)
	ListImages(context.Context, int, int, string) (model.MediaAssetPage, error)
	ArchiveImage(context.Context, uuid.UUID) error
}
