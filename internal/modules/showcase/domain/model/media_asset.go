package model

import (
	"time"

	"github.com/google/uuid"
)

// MediaAsset is one reusable Cloudinary image in the showcase library.
type MediaAsset struct {
	ID           uuid.UUID  `json:"id"`
	PublicID     string     `json:"-"`
	URL          string     `json:"url"`
	OriginalName string     `json:"originalName"`
	Width        int        `json:"width"`
	Height       int        `json:"height"`
	CreatedAt    time.Time  `json:"createdAt"`
	ArchivedAt   *time.Time `json:"-"`
}

// MediaAssetPage is the paginated projection returned to the administrator.
type MediaAssetPage struct {
	Items    []MediaAsset `json:"items"`
	Page     int          `json:"page"`
	PageSize int          `json:"pageSize"`
	Total    int64        `json:"total"`
}
