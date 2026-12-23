// Package dto defines the JSON request bodies of the showcase endpoints.
package dto

import "encoding/json"

// SaveRequest carries a draft document and the version the editor last read.
type SaveRequest struct {
	Document json.RawMessage `json:"document"`
	Version  int64           `json:"version"`
}

// PublishRequest carries the draft version to promote.
type PublishRequest struct {
	Version int64 `json:"version"`
}
