package implement

import (
	"errors"
	"testing"

	domainerror "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/error"
)

func TestValidateLayout(t *testing.T) {
	valid := []byte(`{"sections":[{"id":"hero","name":"Hero","height":650,"elements":[{"id":"one","type":"artwork","title":{"vi":"Bức tranh"},"imageUrl":"https://res.cloudinary.com/demo/image/upload/sample.jpg","backImageUrl":"https://res.cloudinary.com/demo/image/upload/back.jpg","effectId":"flip","desktop":{"x":10,"y":10,"w":30,"h":40,"rotation":0},"tablet":{"x":5,"y":20,"w":50,"h":40,"rotation":0}}]}]}`)
	if err := Validate(valid); err != nil {
		t.Fatalf("valid document: %v", err)
	}
	for _, input := range []string{
		`null`,
		`{"sections":[{"id":"a","name":"A","height":300,"elements":[{"id":"x","type":"text","title":{"vi":"X"},"effectId":"script","desktop":{"x":0,"y":0,"w":10,"h":10},"tablet":{"x":0,"y":0,"w":10,"h":10}}]}]}`,
		`{"sections":[{"id":"a","name":"A","height":300,"elements":[{"id":"x","type":"text","title":{"vi":"X"},"effectId":"none","desktop":{"x":90,"y":0,"w":20,"h":10},"tablet":{"x":0,"y":0,"w":10,"h":10}}]}]}`,
		`{"sections":[{"id":"a","name":"A","height":300,"elements":[{"id":"x","type":"artwork","title":{"vi":"X"},"backImageUrl":"https://example.com/back.jpg","effectId":"flip","desktop":{"x":0,"y":0,"w":10,"h":10},"tablet":{"x":0,"y":0,"w":10,"h":10}}]}]}`,
	} {
		if err := Validate([]byte(input)); !errors.Is(err, domainerror.ErrInvalid) {
			t.Errorf("expected invalid for %s, got %v", input, err)
		}
	}
}

func TestValidateAllowsIncompleteMultiImageDraft(t *testing.T) {
	draft := []byte(`{"sections":[{"id":"hero","name":"Hero","height":650,"effectId":"deck","effectElementIds":[],"elements":[{"id":"one","type":"artwork","title":{"vi":"Bức tranh"},"effectId":"fan","effectSources":[],"desktop":{"x":10,"y":10,"w":30,"h":40,"rotation":0},"tablet":{"x":5,"y":20,"w":50,"h":40,"rotation":0}}]}]}`)
	if err := Validate(draft); err != nil {
		t.Fatalf("incomplete draft should remain editable: %v", err)
	}
	if err := validateDocument(draft, true); !errors.Is(err, domainerror.ErrInvalid) {
		t.Fatalf("incomplete multi-image effect must not publish: %v", err)
	}
}

func TestValidateMultiImageSourcesAndSectionEffect(t *testing.T) {
	document := []byte(`{"smoothScroll":true,"sections":[{"id":"hero","name":"Hero","height":650,"effectId":"curved","effectElementIds":["one","two"],"elements":[{"id":"one","type":"artwork","title":{"vi":"Một"},"imageUrl":"https://res.cloudinary.com/demo/image/upload/one.jpg","gallery":["https://res.cloudinary.com/demo/image/upload/detail.jpg"],"effectId":"deck","effectSources":[{"id":"main","source":"main","enabled":true},{"id":"gallery","source":"gallery","galleryIndex":0,"enabled":true}],"desktop":{"x":0,"y":0,"w":40,"h":40,"rotation":0},"tablet":{"x":0,"y":0,"w":40,"h":40,"rotation":0}},{"id":"two","type":"artwork","title":{"vi":"Hai"},"imageUrl":"https://res.cloudinary.com/demo/image/upload/two.jpg","effectId":"float3d","desktop":{"x":45,"y":0,"w":40,"h":40,"rotation":0},"tablet":{"x":45,"y":0,"w":40,"h":40,"rotation":0}}]}]}`)
	if err := validateDocument(document, true); err != nil {
		t.Fatalf("valid published effects: %v", err)
	}
}
