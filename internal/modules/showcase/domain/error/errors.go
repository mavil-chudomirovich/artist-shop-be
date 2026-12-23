// Package domainerror defines the domain errors returned by the showcase use cases.
package domainerror

import "errors"

// ErrInvalid reports a document or image payload that fails validation.
var ErrInvalid = errors.New("invalid showcase document")

// ErrConflict reports a save or publish against a stale draft version.
var ErrConflict = errors.New("showcase version conflict")

// ErrMediaAssetNotFound reports an archive target that is missing or already archived.
var ErrMediaAssetNotFound = errors.New("showcase media asset not found")
