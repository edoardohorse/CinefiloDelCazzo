package films

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/cinefilodelcazzo/api/internal/auth"
	"github.com/cinefilodelcazzo/api/internal/httpx"
)

const maxThumbnail = 20 << 20

var allowedMIME = map[string]bool{"image/jpeg": true, "image/png": true, "image/webp": true}

// Store is the persistence interface used by the handlers.
type Store interface {
	List(ctx context.Context, owner string, q ListQuery) ([]Film, error)
	Get(ctx context.Context, owner string, id int64) (Film, error)
	// GetByRef finds a film by slug, old slug or numeric id.
	GetByRef(ctx context.Context, owner, ref string) (Film, error)
	Create(ctx context.Context, owner string, in Input) (Film, error)
	Update(ctx context.Context, owner string, id int64, in Input) (Film, error)
	SetSeen(ctx context.Context, owner string, id int64, seen bool) (Film, error)
	SetPlatforms(ctx context.Context, owner string, id int64, platforms []string) (Film, error)
	Reorder(ctx context.Context, owner string, t Type, ids []int64) error
	Delete(ctx context.Context, owner string, id int64) error
	Thumbnail(ctx context.Context, owner string, id int64) (Thumbnail, error)
}

// PosterFetcher downloads a remote cover (e.g. a TMDB poster) chosen in the autocomplete.
type PosterFetcher interface {
	FetchPoster(ctx context.Context, url string) ([]byte, string, error)
}

// PlatformChecker returns the current streaming platforms of a TMDB title.
type PlatformChecker interface {
	Platforms(ctx context.Context, mediaType string, id int64) ([]string, error)
}

type Handler struct {
	store     Store
	posters   PosterFetcher
	platforms PlatformChecker
}

// NewHandler builds the films routes. posters may be nil to disable posterUrl,
// platforms may be nil to skip refreshing platforms when a film is opened.
func NewHandler(s Store, posters PosterFetcher, platforms PlatformChecker) *Handler {
	return &Handler{store: s, posters: posters, platforms: platforms}
}

// platformCheckTimeout bounds the TMDB call made when a film page is opened.
const platformCheckTimeout = 3 * time.Second

// refreshPlatforms re-reads the platforms of a TMDB-linked film and stores them
// when they changed. On any TMDB error the stored ones are kept.
func (h *Handler) refreshPlatforms(r *http.Request, f Film) Film {
	if h.platforms == nil || f.TMDBID == nil || f.TMDBType == nil {
		return f
	}
	ctx, cancel := context.WithTimeout(r.Context(), platformCheckTimeout)
	defer cancel()
	current, err := h.platforms.Platforms(ctx, *f.TMDBType, *f.TMDBID)
	if err != nil {
		slog.WarnContext(r.Context(), "platform check failed", "film", f.ID, "err", err)
		return f
	}
	if slices.Equal(current, f.Platforms) {
		return f
	}
	updated, err := h.store.SetPlatforms(r.Context(), owner(r), f.ID, current)
	if err != nil {
		slog.WarnContext(r.Context(), "saving platforms failed", "film", f.ID, "err", err)
		return f
	}
	return updated
}

// readInput parses the form and, when no file was uploaded, downloads posterUrl.
func (h *Handler) readInput(w http.ResponseWriter, r *http.Request) (Input, bool) {
	in, err := parseInput(r)
	if err != nil {
		httpx.Error(w, http.StatusBadRequest, err.Error())
		return in, false
	}
	if in.Thumbnail == nil && in.PosterURL != "" {
		if h.posters == nil {
			httpx.Error(w, http.StatusBadRequest, "posterUrl non supportato")
			return in, false
		}
		data, mime, err := h.posters.FetchPoster(r.Context(), in.PosterURL)
		if err != nil {
			slog.WarnContext(r.Context(), "poster download failed", "url", in.PosterURL, "err", err)
			httpx.Error(w, http.StatusBadRequest, "impossibile scaricare la copertina")
			return in, false
		}
		in.Thumbnail, in.ThumbnailMIME, in.RemoveThumbnail = data, mime, false
	}
	return in, true
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/films", h.list)
	r.Post("/films", h.create)
	r.Get("/films/{id}", h.get)
	r.Put("/films/{id}", h.update)
	r.Patch("/films/{id}/seen", h.setSeen)
	r.Delete("/films/{id}", h.delete)
	r.Put("/queue/{type}", h.reorder)
	r.Get("/films/{id}/thumbnail", h.thumbnail)
}

func owner(r *http.Request) string { return auth.FromContext(r.Context()).Username }

func (h *Handler) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, ErrDuplicate):
		httpx.Error(w, http.StatusConflict, err.Error())
	default:
		slog.ErrorContext(r.Context(), "request failed", "path", r.URL.Path, "err", err)
		httpx.Error(w, http.StatusInternalServerError, "internal server error")
	}
}

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid film id")
		return 0, false
	}
	return id, true
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	s := Sort{Field: r.URL.Query().Get("sort"), Desc: r.URL.Query().Get("order") == "desc"}
	if _, ok := sortColumns[s.Field]; s.Field != "" && !ok {
		httpx.Error(w, http.StatusBadRequest, "invalid sort field")
		return
	}
	q := ListQuery{
		Sort:     s,
		Q:        strings.TrimSpace(r.URL.Query().Get("q")),
		Upcoming: r.URL.Query().Get("upcoming") == "true",
	}
	list, err := h.store.List(r.Context(), owner(r), q)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, list)
}

// get takes a slug (or an old slug, or a numeric id): the page URLs use slugs.
func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	f, err := h.store.GetByRef(r.Context(), owner(r), chi.URLParam(r, "id"))
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, h.refreshPlatforms(r, f))
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	in, ok := h.readInput(w, r)
	if !ok {
		return
	}
	f, err := h.store.Create(r.Context(), owner(r), in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, f)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	in, ok := h.readInput(w, r)
	if !ok {
		return
	}
	f, err := h.store.Update(r.Context(), owner(r), id, in)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, f)
}

func (h *Handler) setSeen(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var body struct {
		Seen *bool `json:"seen"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Seen == nil {
		httpx.Error(w, http.StatusBadRequest, `body must be {"seen": true|false}`)
		return
	}
	f, err := h.store.SetSeen(r.Context(), owner(r), id, *body.Seen)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, f)
}

// maxQueue bounds the ids accepted by one reorder.
const maxQueue = 1000

func (h *Handler) reorder(w http.ResponseWriter, r *http.Request) {
	t := Type(chi.URLParam(r, "type"))
	if !t.Valid() {
		httpx.Error(w, http.StatusBadRequest, "type must be film, series or anime")
		return
	}
	var body struct {
		IDs []int64 `json:"ids"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.IDs == nil {
		httpx.Error(w, http.StatusBadRequest, `body must be {"ids": [...]}`)
		return
	}
	if len(body.IDs) > maxQueue {
		httpx.Error(w, http.StatusBadRequest, "too many ids")
		return
	}
	if err := h.store.Reorder(r.Context(), owner(r), t, body.IDs); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	if err := h.store.Delete(r.Context(), owner(r), id); err != nil {
		h.fail(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) thumbnail(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	t, err := h.store.Thumbnail(r.Context(), owner(r), id)
	if err != nil {
		h.fail(w, r, err)
		return
	}
	etag := fmt.Sprintf(`"%d-%d"`, id, t.UpdatedAt.UnixMilli())
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "private, max-age=86400")
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if t.MIME == "" {
		t.MIME = http.DetectContentType(t.Data)
	}
	w.Header().Set("Content-Type", t.MIME)
	_, _ = w.Write(t.Data)
}

// parseInput reads a multipart (or urlencoded) film form.
func parseInput(r *http.Request) (Input, error) {
	var in Input
	r.Body = http.MaxBytesReader(nil, r.Body, maxThumbnail+1<<20)
	if err := r.ParseMultipartForm(1 << 20); err != nil && !errors.Is(err, http.ErrNotMultipart) {
		return in, fmt.Errorf("invalid form: %w", err)
	}
	in.Name = strings.TrimSpace(r.FormValue("name"))
	if in.Name == "" || len(in.Name) > 255 {
		return in, errors.New("name is required (max 255 chars)")
	}
	if d := strings.TrimSpace(r.FormValue("description")); d != "" {
		if len(d) > 1000 {
			return in, errors.New("description is too long (max 1000 chars)")
		}
		in.Description = &d
	}
	in.Type = Type(r.FormValue("type"))
	if in.Type == "" {
		in.Type = TypeFilm
	}
	if !in.Type.Valid() {
		return in, errors.New("type must be film, series or anime")
	}
	var err error
	if in.ReleaseDate, err = parseDate(r.FormValue("releaseDate")); err != nil {
		return in, fmt.Errorf("releaseDate: %w", err)
	}
	if in.EndDate, err = parseDate(r.FormValue("endDate")); err != nil {
		return in, fmt.Errorf("endDate: %w", err)
	}
	if r.MultipartForm != nil || r.PostForm != nil {
		for _, l := range r.Form["links"] {
			if l = strings.TrimSpace(l); l != "" {
				in.Links = append(in.Links, l)
			}
		}
	}
	in.Seen = r.FormValue("seen") == "true"
	in.InLibrary = r.FormValue("inLibrary") == "true"
	if raw := strings.TrimSpace(r.FormValue("tmdbId")); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		kind := r.FormValue("tmdbType")
		if err != nil || id <= 0 || (kind != "movie" && kind != "tv") {
			return in, errors.New("tmdbId/tmdbType non validi")
		}
		in.TMDBID, in.TMDBType = &id, &kind
	}
	if r.MultipartForm != nil || r.PostForm != nil {
		seen := map[string]bool{}
		for _, p := range r.Form["platforms"] {
			if p = strings.TrimSpace(p); p != "" && !seen[p] {
				if len(p) > 50 {
					return in, errors.New("platform name is too long (max 50 chars)")
				}
				seen[p] = true
				in.Platforms = append(in.Platforms, p)
			}
		}
		if len(in.Platforms) > 20 {
			return in, errors.New("too many platforms (max 20)")
		}
	}
	in.RemoveThumbnail = r.FormValue("removeThumbnail") == "true"
	in.PosterURL = strings.TrimSpace(r.FormValue("posterUrl"))

	file, hdr, err := r.FormFile("thumbnail")
	if errors.Is(err, http.ErrMissingFile) || errors.Is(err, http.ErrNotMultipart) {
		return in, nil
	}
	if err != nil {
		return in, fmt.Errorf("thumbnail: %w", err)
	}
	defer file.Close()
	if hdr.Size > maxThumbnail {
		return in, errors.New("thumbnail must be smaller than 20MB")
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return in, fmt.Errorf("thumbnail: %w", err)
	}
	mime := http.DetectContentType(data)
	if !allowedMIME[mime] {
		return in, errors.New("thumbnail must be jpeg, png or webp")
	}
	in.Thumbnail, in.ThumbnailMIME = data, mime
	return in, nil
}

func parseDate(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	if len(s) > 10 { // accept full ISO timestamps from legacy clients
		s = s[:10]
	}
	t, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return nil, errors.New("must be YYYY-MM-DD")
	}
	return &t, nil
}
