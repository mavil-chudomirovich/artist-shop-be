package implement

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/model"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/media"
)

type mediaStoreStub struct {
	ref     media.Reference
	removed bool
}

func (stub *mediaStoreStub) Upload(context.Context, []byte, int) (media.Reference, error) {
	return stub.ref, nil
}

func (stub *mediaStoreStub) Remove(context.Context, media.Reference) error {
	stub.removed = true
	return nil
}

type mediaAssetRepositoryStub struct {
	created model.MediaAsset
	page    model.MediaAssetPage
	pageArg int
	sizeArg int
	search  string
	archive uuid.UUID
	err     error
}

func (stub *mediaAssetRepositoryStub) Create(_ context.Context, asset model.MediaAsset) (model.MediaAsset, error) {
	stub.created = asset
	asset.ID = uuid.New()
	return asset, stub.err
}

func (stub *mediaAssetRepositoryStub) List(_ context.Context, page, pageSize int, search string) (model.MediaAssetPage, error) {
	stub.pageArg = page
	stub.sizeArg = pageSize
	stub.search = search
	return stub.page, stub.err
}

func (stub *mediaAssetRepositoryStub) Archive(_ context.Context, id uuid.UUID) error {
	stub.archive = id
	return stub.err
}

func TestUploadImagePersistsReusableReference(t *testing.T) {
	assets := &mediaAssetRepositoryStub{}
	store := &mediaStoreStub{ref: media.Reference{
		PublicID: "artist-shop/showcase/one",
		URL:      "https://res.cloudinary.com/demo/image/upload/one.jpg",
		Width:    1200,
		Height:   800,
	}}
	service := Service{Assets: assets, Media: store}

	asset, err := service.UploadImage(context.Background(), []byte("image"), " artwork.jpg ")
	if err != nil {
		t.Fatalf("upload image: %v", err)
	}
	if asset.ID == uuid.Nil || asset.OriginalName != "artwork.jpg" || asset.Width != 1200 || asset.Height != 800 {
		t.Fatalf("unexpected asset: %+v", asset)
	}
	if assets.created.PublicID != store.ref.PublicID || assets.created.URL != store.ref.URL {
		t.Fatalf("media reference was not persisted: %+v", assets.created)
	}
}

func TestListImagesNormalizesPagination(t *testing.T) {
	assets := &mediaAssetRepositoryStub{page: model.MediaAssetPage{Items: []model.MediaAsset{}}}
	service := Service{Assets: assets}

	if _, err := service.ListImages(context.Background(), 0, 1000, "  print  "); err != nil {
		t.Fatalf("list images: %v", err)
	}
	if assets.pageArg != 1 || assets.sizeArg != 30 || assets.search != "print" {
		t.Fatalf("unexpected normalized arguments: page=%d size=%d search=%q", assets.pageArg, assets.sizeArg, assets.search)
	}
}
