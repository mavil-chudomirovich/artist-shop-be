// Package implement contains the showcase use cases: document editing, publishing and the reusable image library.
package implement

import (
	"context"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/google/uuid"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/constant"
	domainerror "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/error"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/model"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/repository"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/media"
)

var detailCodePattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// Service implements the showcase use cases over its repositories and media store.
type Service struct {
	Documents repository.DocumentRepository
	Assets    repository.MediaAssetRepository
	Media     media.Store
}

// UploadImage stores one image in the media store and records it in the reusable library.
func (s Service) UploadImage(ctx context.Context, content []byte, originalName string) (model.MediaAsset, error) {
	ref, err := s.Media.Upload(ctx, content, 2400)
	if err != nil {
		return model.MediaAsset{}, err
	}
	asset := model.MediaAsset{
		PublicID:     ref.PublicID,
		URL:          ref.URL,
		OriginalName: strings.TrimSpace(originalName),
		Width:        ref.Width,
		Height:       ref.Height,
	}
	if asset.OriginalName == "" {
		asset.OriginalName = "showcase-image"
	}
	asset.OriginalName = truncateRunes(asset.OriginalName, 255)
	asset, err = s.Assets.Create(ctx, asset)
	if err != nil {
		_ = s.Media.Remove(ctx, ref)
		return model.MediaAsset{}, err
	}
	return asset, nil
}

func truncateRunes(value string, limit int) string {
	runes := []rune(value)
	if len(runes) <= limit {
		return value
	}
	return string(runes[:limit])
}

// ListImages returns one page of active library assets, normalizing the pagination range.
func (s Service) ListImages(ctx context.Context, page, pageSize int, search string) (model.MediaAssetPage, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 60 {
		pageSize = 30
	}
	return s.Assets.List(ctx, page, pageSize, strings.TrimSpace(search))
}

// ArchiveImage hides one library asset without touching its Cloudinary object or published references.
func (s Service) ArchiveImage(ctx context.Context, id uuid.UUID) error {
	return s.Assets.Archive(ctx, id)
}

// Public returns the last published snapshot.
func (s Service) Public(ctx context.Context) (model.Snapshot, error) { return s.Documents.Public(ctx) }

// Draft returns the editable draft snapshot and its version.
func (s Service) Draft(ctx context.Context) (model.Snapshot, error) { return s.Documents.Draft(ctx) }

// Save validates a draft document and stores it only when the supplied version is current.
func (s Service) Save(ctx context.Context, data []byte, version int64) (model.Snapshot, error) {
	if err := Validate(data); err != nil {
		return model.Snapshot{}, err
	}
	return s.Documents.Save(ctx, data, version)
}

// Publish promotes the draft to the public snapshot after validating it is publish-ready.
func (s Service) Publish(ctx context.Context, version int64) (model.Snapshot, error) {
	draft, err := s.Documents.Draft(ctx)
	if err != nil {
		return model.Snapshot{}, err
	}
	if err = validateDocument(draft.Document, true); err != nil {
		return model.Snapshot{}, err
	}
	return s.Documents.Publish(ctx, version)
}

// Validate checks that a draft document is well formed and only uses registered effects.
func Validate(data []byte) error {
	return validateDocument(data, false)
}

func validateDocument(data []byte, requirePublishReady bool) error {
	var doc model.Document
	if len(data) > 1<<20 || string(data) == "null" || json.Unmarshal(data, &doc) != nil || len(doc.Sections) > 30 {
		return domainerror.ErrInvalid
	}
	sections := map[string]bool{}
	elements := map[string]bool{}
	elementByID := map[string]model.Element{}
	codes := map[string]bool{}
	for _, section := range doc.Sections {
		sectionEffect := section.EffectID
		if sectionEffect == "" {
			sectionEffect = "none"
		}
		if section.ID == "" || sections[section.ID] || strings.TrimSpace(section.Name) == "" || section.Height < 300 || section.Height > 2000 || len(section.Elements) > 80 || !constant.SectionEffects[sectionEffect] || len(section.EffectElementIDs) > 80 {
			return domainerror.ErrInvalid
		}
		sections[section.ID] = true
		for _, item := range section.Elements {
			if item.ID == "" || elements[item.ID] || !constant.Effects[item.EffectID] || (item.Type != "image" && item.Type != "text" && item.Type != "artwork") || strings.TrimSpace(item.Title.VI) == "" || !validRect(item.Desktop) || !validRect(item.Tablet) {
				return domainerror.ErrInvalid
			}
			if (item.EffectID == "fold" && item.Type != "text") || (item.Type == "text" && (item.EffectID == "flip" || item.EffectID == "float3d" || item.EffectID == "fan" || item.EffectID == "deck" || item.EffectID == "curved")) || (item.EffectID == "flip" && item.Type != "artwork") {
				return domainerror.ErrInvalid
			}
			if item.DetailCode != "" {
				if item.Type != "artwork" || len(item.DetailCode) > 140 || !detailCodePattern.MatchString(item.DetailCode) || codes[item.DetailCode] {
					return domainerror.ErrInvalid
				}
				codes[item.DetailCode] = true
			}
			if item.Year < 0 || item.Year > 3000 || len(item.Gallery) > 20 || len(item.EffectSources) > 40 {
				return domainerror.ErrInvalid
			}
			if item.Type != "text" && item.ImageURL != "" && !validURL(item.ImageURL) {
				return domainerror.ErrInvalid
			}
			if item.BackImageURL != "" && (item.Type != "artwork" || !validURL(item.BackImageURL)) {
				return domainerror.ErrInvalid
			}
			for _, image := range item.Gallery {
				if !validURL(image) {
					return domainerror.ErrInvalid
				}
			}
			if item.Type == "text" && item.ImageURL != "" {
				return domainerror.ErrInvalid
			}
			elements[item.ID] = true
			elementByID[item.ID] = item
		}
	}
	for _, section := range doc.Sections {
		seenSectionItems := map[string]bool{}
		sectionElementIDs := map[string]bool{}
		for _, item := range section.Elements {
			sectionElementIDs[item.ID] = true
		}
		for _, elementID := range section.EffectElementIDs {
			if seenSectionItems[elementID] || !sectionElementIDs[elementID] {
				return domainerror.ErrInvalid
			}
			seenSectionItems[elementID] = true
		}
		for _, item := range section.Elements {
			seenSources := map[string]bool{}
			for _, source := range item.EffectSources {
				if source.ID == "" || seenSources[source.ID] {
					return domainerror.ErrInvalid
				}
				seenSources[source.ID] = true
				switch source.Source {
				case "main":
					if source.ElementID != "" || source.GalleryIndex != 0 {
						return domainerror.ErrInvalid
					}
				case "gallery":
					if source.ElementID != "" || source.GalleryIndex < 0 || source.GalleryIndex >= len(item.Gallery) {
						return domainerror.ErrInvalid
					}
				case "element":
					referenced, ok := elementByID[source.ElementID]
					if !ok || referenced.Type == "text" || referenced.ImageURL == "" || source.GalleryIndex != 0 {
						return domainerror.ErrInvalid
					}
				default:
					return domainerror.ErrInvalid
				}
			}
			if requirePublishReady {
				if item.Type != "text" && item.ImageURL == "" {
					return domainerror.ErrInvalid
				}
				if item.EffectID == "fan" || item.EffectID == "deck" || item.EffectID == "curved" {
					if resolvedSourceCount(item, elementByID) < 2 {
						return domainerror.ErrInvalid
					}
				}
			}
		}
		if requirePublishReady && section.EffectID != "" && section.EffectID != "none" {
			ids := section.EffectElementIDs
			if ids == nil {
				for _, item := range section.Elements {
					if item.Type != "text" {
						ids = append(ids, item.ID)
					}
				}
			}
			ready := 0
			for _, id := range ids {
				if item, ok := elementByID[id]; ok && item.ImageURL != "" {
					ready++
				}
			}
			if ready < 2 {
				return domainerror.ErrInvalid
			}
		}
	}
	return nil
}

func resolvedSourceCount(item model.Element, elements map[string]model.Element) int {
	if item.EffectSources == nil {
		count := len(item.Gallery)
		if item.ImageURL != "" {
			count++
		}
		return count
	}
	count := 0
	for _, source := range item.EffectSources {
		if !source.Enabled {
			continue
		}
		switch source.Source {
		case "main":
			if item.ImageURL != "" {
				count++
			}
		case "gallery":
			if source.GalleryIndex >= 0 && source.GalleryIndex < len(item.Gallery) {
				count++
			}
		case "element":
			if referenced, ok := elements[source.ElementID]; ok && referenced.ImageURL != "" {
				count++
			}
		}
	}
	return count
}
func validURL(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && u.Scheme == "https" && u.Host == "res.cloudinary.com" && u.User == nil && len(raw) <= 2048
}
func validRect(r model.Rect) bool {
	return r.X >= 0 && r.Y >= 0 && r.W > 0 && r.H > 0 && r.X+r.W <= 100 && r.Y+r.H <= 100 && r.Rotation >= -180 && r.Rotation <= 180
}
