package httpapi

import (
	"bytes"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestImageRejectsSourcesOutsideConfiguredCloud(t *testing.T) {
	handler := New(nil, slog.New(slog.DiscardHandler), nil, "demo")
	cases := []string{
		"",
		"http://res.cloudinary.com/demo/image/upload/one.jpg",
		"https://example.com/demo/image/upload/one.jpg",
		"https://user:pass@res.cloudinary.com/demo/image/upload/one.jpg",
		"https://res.cloudinary.com/demo/image/upload/one.jpg?download=1",
		"https://res.cloudinary.com/demo/image/upload/one.jpg#fragment",
		"https://res.cloudinary.com/other/image/upload/one.jpg",
		"https://res.cloudinary.com/demo/video/upload/one.mp4",
		"https://res.cloudinary.com/demo/image/upload/" + strings.Repeat("a", 2100),
	}
	for _, raw := range cases {
		request := httptest.NewRequest(http.MethodGet, "/image?url="+url.QueryEscape(raw), nil)
		recorder := httptest.NewRecorder()
		handler.Image(recorder, request)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("url %q: status = %d, want %d", raw, recorder.Code, http.StatusBadRequest)
		}
	}

	withoutCloud := New(nil, slog.New(slog.DiscardHandler), nil, "")
	recorder := httptest.NewRecorder()
	withoutCloud.Image(recorder, httptest.NewRequest(http.MethodGet, "/image?url=https://res.cloudinary.com/demo/image/upload/one.jpg", nil))
	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("missing cloud name should reject: status = %d", recorder.Code)
	}
}

func TestUploadImageRejectsInvalidPayloads(t *testing.T) {
	handler := New(nil, slog.New(slog.DiscardHandler), nil, "demo")

	multipartBody := func(name string, content []byte) (*bytes.Buffer, string) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("image", name)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err = part.Write(content); err != nil {
			t.Fatalf("write part: %v", err)
		}
		if err = writer.Close(); err != nil {
			t.Fatalf("close writer: %v", err)
		}
		return body, writer.FormDataContentType()
	}

	for _, tc := range []struct {
		name    string
		content []byte
	}{
		{name: "notes.txt", content: []byte("not an image")},
		{name: "empty.jpg", content: nil},
		{name: "huge.jpg", content: bytes.Repeat([]byte{0xFF}, 10<<20+65<<10)},
	} {
		body, contentType := multipartBody(tc.name, tc.content)
		request := httptest.NewRequest(http.MethodPost, "/images", body)
		request.Header.Set("Content-Type", contentType)
		recorder := httptest.NewRecorder()
		handler.UploadImage(recorder, request)
		if recorder.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want %d", tc.name, recorder.Code, http.StatusBadRequest)
		}
	}
}
