// Package httpapi exposes the public and admin showcase HTTP endpoints.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	appinterface "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/application/interface"
	domainerror "github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/domain/error"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/modules/showcase/presentation/dto"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/access"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/audit"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/httpx"
	"github.com/mavil-chudomirovich/artist-shop-be/internal/share/middleware"
)

// Handler serves the showcase public routes and the administrator editor routes.
type Handler struct {
	service   appinterface.Service
	logger    *slog.Logger
	audit     audit.Emitter
	cloudName string
}

// New builds the showcase HTTP handler.
func New(s appinterface.Service, l *slog.Logger, a audit.Emitter, cloudName string) *Handler {
	return &Handler{service: s, logger: l, audit: a, cloudName: cloudName}
}
func (h *Handler) record(r *http.Request, action string, version int64) {
	identity, ok := middleware.IdentityFromContext(r.Context())
	if !ok {
		return
	}
	actor, err := uuid.Parse(identity.Subject)
	if err != nil {
		return
	}
	h.audit.Emit(r.Context(), audit.Event{ActorID: &actor, ActorRole: identity.Role, Action: action, TargetType: "showcase", TargetID: "main", Outcome: audit.Outcome("SUCCESS"), Metadata: map[string]any{"version": version}})
}

// Router mounts the public showcase endpoints.
func (h *Handler) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/", h.Public)
	r.Get("/image", h.Image)
	return r
}

// Image streams an uploaded Cloudinary image after checking it belongs to the configured cloud.
//
//	@Summary		Get showcase image
//	@Tags			Showcase
//	@Produce		image/jpeg,image/png,image/webp
//	@Param			url	query	string	true	"Cloudinary image URL"
//	@Success		200
//	@Failure		400	{object}	httpx.SwaggerError
//	@Failure		502	{object}	httpx.SwaggerError
//	@Router			/showcase/image [get]
func (h *Handler) Image(w http.ResponseWriter, r *http.Request) {
	raw := r.URL.Query().Get("url")
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.Scheme != "https" || u.Host != "res.cloudinary.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || h.cloudName == "" || !strings.HasPrefix(u.Path, "/"+h.cloudName+"/image/upload/") {
		http.Error(w, "Invalid image URL", http.StatusBadRequest)
		return
	}
	upstream, err := http.NewRequestWithContext(r.Context(), http.MethodGet, raw, nil)
	if err != nil {
		http.Error(w, "Invalid image URL", http.StatusBadRequest)
		return
	}
	client := &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(upstream)
	if err != nil {
		http.Error(w, "Image unavailable", http.StatusBadGateway)
		return
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusOK {
		http.Error(w, "Image unavailable", http.StatusBadGateway)
		return
	}
	contentType, _, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	if err != nil || (contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp") {
		http.Error(w, "Invalid image type", http.StatusBadGateway)
		return
	}
	const maxImageBytes = 12 << 20
	if response.ContentLength > maxImageBytes {
		http.Error(w, "Image unavailable", http.StatusBadGateway)
		return
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxImageBytes+1))
	if err != nil || len(body) == 0 || len(body) > maxImageBytes {
		http.Error(w, "Image unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	_, _ = w.Write(body)
}

// AdminRouter mounts the administrator showcase routes behind the ADMIN role guard.
func (h *Handler) AdminRouter(hooks middleware.AuthHooks) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequireRole(hooks, string(access.RoleAdmin)))
	r.Get("/", h.Draft)
	r.Put("/", h.Save)
	r.Post("/publish", h.Publish)
	r.Get("/images", h.ListImages)
	r.Post("/images", h.UploadImage)
	r.Delete("/images/{imageID}", h.ArchiveImage)
	return r
}

// ListImages returns reusable active showcase images.
//
//	@Summary		List showcase image library (ADMIN)
//	@Tags			Showcase
//	@Produce		json
//	@Security		BearerAuth
//	@Param			page		query		int		false	"Page number"
//	@Param			pageSize	query		int		false	"Items per page, maximum 60"
//	@Param			search		query		string	false	"Filename search"
//	@Success		200			{object}	httpx.SwaggerSuccess
//	@Failure		401			{object}	httpx.SwaggerError
//	@Failure		403			{object}	httpx.SwaggerError
//	@Failure		500			{object}	httpx.SwaggerError
//	@Router			/admin/showcase/images [get]
func (h *Handler) ListImages(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	pageSize, _ := strconv.Atoi(r.URL.Query().Get("pageSize"))
	result, err := h.service.ListImages(r.Context(), page, pageSize, r.URL.Query().Get("search"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.WriteSuccess(w, r, http.StatusOK, result)
}

// UploadImage stores one showcase image and returns its public URL.
//
//	@Summary		Upload showcase image (ADMIN)
//	@Tags			Showcase
//	@Accept			multipart/form-data
//	@Produce		json
//	@Security		BearerAuth
//	@Param			image	formData	file	true	"JPEG, PNG or WebP image, maximum 10 MB"
//	@Success		201		{object}	httpx.SwaggerSuccess
//	@Failure		400		{object}	httpx.SwaggerError
//	@Failure		401		{object}	httpx.SwaggerError
//	@Failure		403		{object}	httpx.SwaggerError
//	@Failure		500		{object}	httpx.SwaggerError
//	@Router			/admin/showcase/images [post]
func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	const maxImageBytes = 10 << 20
	// Allow room for multipart boundaries and part headers on top of the file itself.
	r.Body = http.MaxBytesReader(w, r.Body, maxImageBytes+64<<10)
	if err := r.ParseMultipartForm(maxImageBytes); err != nil {
		httpx.WriteError(w, r, httpx.New(httpx.CodeValidation), h.logger)
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		httpx.WriteError(w, r, httpx.New(httpx.CodeValidation), h.logger)
		return
	}
	defer func() { _ = file.Close() }()
	content, err := io.ReadAll(io.LimitReader(file, maxImageBytes+1))
	if err != nil || len(content) == 0 || len(content) > maxImageBytes {
		httpx.WriteError(w, r, httpx.New(httpx.CodeValidation), h.logger)
		return
	}
	switch http.DetectContentType(content) {
	case "image/jpeg", "image/png", "image/webp":
	default:
		httpx.WriteError(w, r, httpx.New(httpx.CodeValidation), h.logger)
		return
	}
	asset, err := h.service.UploadImage(r.Context(), content, header.Filename)
	if err != nil {
		httpx.WriteError(w, r, httpx.Wrap(err, httpx.CodeInternal), h.logger)
		return
	}
	h.recordMedia(r, "SHOWCASE_MEDIA_UPLOADED", asset.ID)
	httpx.WriteSuccess(w, r, http.StatusCreated, asset)
}

// ArchiveImage hides one image from the reusable library without deleting its Cloudinary bytes.
//
//	@Summary		Archive showcase library image (ADMIN)
//	@Tags			Showcase
//	@Produce		json
//	@Security		BearerAuth
//	@Param			imageID	path	string	true	"Media asset UUID"
//	@Success		204
//	@Failure		400	{object}	httpx.SwaggerError
//	@Failure		401	{object}	httpx.SwaggerError
//	@Failure		403	{object}	httpx.SwaggerError
//	@Failure		404	{object}	httpx.SwaggerError
//	@Router			/admin/showcase/images/{imageID} [delete]
func (h *Handler) ArchiveImage(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "imageID"))
	if err != nil {
		httpx.WriteError(w, r, httpx.New(httpx.CodeValidation), h.logger)
		return
	}
	if err = h.service.ArchiveImage(r.Context(), id); err != nil {
		h.fail(w, r, err)
		return
	}
	h.recordMedia(r, "SHOWCASE_MEDIA_ARCHIVED", id)
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) recordMedia(r *http.Request, action string, id uuid.UUID) {
	identity, ok := middleware.IdentityFromContext(r.Context())
	if !ok {
		return
	}
	actor, err := uuid.Parse(identity.Subject)
	if err != nil {
		return
	}
	h.audit.Emit(r.Context(), audit.Event{ActorID: &actor, ActorRole: identity.Role, Action: action, TargetType: "showcase_media", TargetID: id.String(), Outcome: audit.Outcome("SUCCESS")})
}
func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	code := httpx.CodeInternal
	if errors.Is(err, domainerror.ErrInvalid) {
		code = httpx.CodeValidation
	}
	if errors.Is(err, domainerror.ErrConflict) {
		code = httpx.CodeConflict
	}
	if errors.Is(err, domainerror.ErrMediaAssetNotFound) {
		code = httpx.CodeNotFound
	}
	httpx.WriteError(w, r, httpx.Wrap(err, code), h.logger)
}

// Public returns the published showcase snapshot.
//
//	@Summary		Get published showcase
//	@Tags			Showcase
//	@Produce		json
//	@Success		200	{object}	httpx.SwaggerSuccess
//	@Failure		500	{object}	httpx.SwaggerError
//	@Router			/showcase [get]
func (h *Handler) Public(w http.ResponseWriter, r *http.Request) {
	s, e := h.service.Public(r.Context())
	if e != nil {
		h.fail(w, r, e)
		return
	}
	httpx.WriteSuccess(w, r, http.StatusOK, s)
}

// Draft returns the editable showcase draft.
//
//	@Summary		Get showcase draft (ADMIN)
//	@Tags			Showcase
//	@Produce		json
//	@Security		BearerAuth
//	@Success		200	{object}	httpx.SwaggerSuccess
//	@Failure		401	{object}	httpx.SwaggerError
//	@Failure		403	{object}	httpx.SwaggerError
//	@Router			/admin/showcase [get]
func (h *Handler) Draft(w http.ResponseWriter, r *http.Request) {
	s, e := h.service.Draft(r.Context())
	if e != nil {
		h.fail(w, r, e)
		return
	}
	httpx.WriteSuccess(w, r, http.StatusOK, s)
}

// Save validates and stores the draft when the supplied version is current.
//
//	@Summary		Save showcase draft (ADMIN)
//	@Tags			Showcase
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		dto.SaveRequest	true	"Draft"
//	@Success		200		{object}	httpx.SwaggerSuccess
//	@Failure		400		{object}	httpx.SwaggerError
//	@Failure		409		{object}	httpx.SwaggerError
//	@Router			/admin/showcase [put]
func (h *Handler) Save(w http.ResponseWriter, r *http.Request) {
	var q dto.SaveRequest
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		h.fail(w, r, domainerror.ErrInvalid)
		return
	}
	s, e := h.service.Save(r.Context(), q.Document, q.Version)
	if e != nil {
		h.fail(w, r, e)
		return
	}
	h.record(r, "SHOWCASE_DRAFT_SAVED", s.Version)
	httpx.WriteSuccess(w, r, http.StatusOK, s)
}

// Publish promotes the validated draft to the published snapshot.
//
//	@Summary		Publish showcase draft (ADMIN)
//	@Tags			Showcase
//	@Accept			json
//	@Produce		json
//	@Security		BearerAuth
//	@Param			request	body		dto.PublishRequest	true	"Draft version"
//	@Success		200		{object}	httpx.SwaggerSuccess
//	@Failure		400		{object}	httpx.SwaggerError
//	@Failure		409		{object}	httpx.SwaggerError
//	@Router			/admin/showcase/publish [post]
func (h *Handler) Publish(w http.ResponseWriter, r *http.Request) {
	var q dto.PublishRequest
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		h.fail(w, r, domainerror.ErrInvalid)
		return
	}
	s, e := h.service.Publish(r.Context(), q.Version)
	if e != nil {
		h.fail(w, r, e)
		return
	}
	h.record(r, "SHOWCASE_PUBLISHED", s.Version)
	httpx.WriteSuccess(w, r, http.StatusOK, s)
}
