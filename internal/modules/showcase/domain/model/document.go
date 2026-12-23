// Package model describes showcase documents, layout elements and reusable media assets.
package model

import "encoding/json"

// Document is a layout snapshot. Positions are normalized percentages per viewport.
type Document struct {
	Sections     []Section `json:"sections"`
	SmoothScroll bool      `json:"smoothScroll,omitempty"`
}

// Section is one horizontal band of the page with its own viewport height and optional section effect.
type Section struct {
	ID               string    `json:"id"`
	Name             string    `json:"name"`
	Height           int       `json:"height"`
	Elements         []Element `json:"elements"`
	EffectID         string    `json:"effectId,omitempty"`
	EffectElementIDs []string  `json:"effectElementIds,omitempty"`
}

// EffectSource identifies one image used by a multi-image element effect.
type EffectSource struct {
	ID           string `json:"id"`
	Source       string `json:"source"`
	ElementID    string `json:"elementId,omitempty"`
	GalleryIndex int    `json:"galleryIndex,omitempty"`
	Enabled      bool   `json:"enabled"`
}

// LocalizedText carries one value per supported language; Vietnamese is required.
type LocalizedText struct {
	VI string `json:"vi"`
	EN string `json:"en,omitempty"`
	ZH string `json:"zh,omitempty"`
}

// Rect is a normalized bounding box in percent plus a rotation in degrees.
type Rect struct {
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	W        float64 `json:"w"`
	H        float64 `json:"h"`
	Rotation float64 `json:"rotation"`
}

// Element is one positioned piece of content: text, image or artwork with its detail profile.
type Element struct {
	ID            string         `json:"id"`
	Type          string         `json:"type"`
	Title         LocalizedText  `json:"title"`
	Description   LocalizedText  `json:"description"`
	ImageURL      string         `json:"imageUrl,omitempty"`
	BackImageURL  string         `json:"backImageUrl,omitempty"`
	DetailCode    string         `json:"detailCode,omitempty"`
	Category      string         `json:"category,omitempty"`
	Collection    string         `json:"collection,omitempty"`
	Material      LocalizedText  `json:"material"`
	Notes         LocalizedText  `json:"notes"`
	Dimensions    string         `json:"dimensions,omitempty"`
	Year          int            `json:"year,omitempty"`
	Gallery       []string       `json:"gallery,omitempty"`
	EffectSources []EffectSource `json:"effectSources,omitempty"`
	EffectID      string         `json:"effectId"`
	Desktop       Rect           `json:"desktop"`
	Tablet        Rect           `json:"tablet"`
	ZIndex        int            `json:"zIndex"`
}

// Snapshot is the API projection of one persisted version.
type Snapshot struct {
	Document json.RawMessage `json:"document"`
	Version  int64           `json:"version"`
}
