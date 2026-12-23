// Package repository defines the persistence ports of the showcase module.
package repository

import (
	"context"

	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/model"
)

// DocumentRepository stores the single draft and published showcase snapshots.
type DocumentRepository interface {
	Public(context.Context) (model.Snapshot, error)
	Draft(context.Context) (model.Snapshot, error)
	Save(context.Context, []byte, int64) (model.Snapshot, error)
	Publish(context.Context, int64) (model.Snapshot, error)
}
