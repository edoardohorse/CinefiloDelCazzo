package tmdb

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/cinefilodelcazzo/api/internal/httpx"
)

// Routes mounts GET /lookup and GET /lookup/{mediaType}/{id}.
func (c *Client) Routes(r chi.Router) {
	r.Get("/lookup", c.search)
	r.Get("/lookup/{mediaType}/{id}", c.details)
}

func (c *Client) fail(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, ErrNotConfigured):
		httpx.Error(w, http.StatusServiceUnavailable, err.Error())
	case errors.Is(err, ErrNotFound):
		httpx.Error(w, http.StatusNotFound, err.Error())
	default:
		slog.ErrorContext(r.Context(), "tmdb lookup failed", "path", r.URL.Path, "err", err)
		httpx.Error(w, http.StatusBadGateway, "ricerca TMDB non disponibile")
	}
}

func (c *Client) search(w http.ResponseWriter, r *http.Request) {
	if !c.Configured() {
		c.fail(w, r, ErrNotConfigured)
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) < 2 {
		httpx.JSON(w, http.StatusOK, []Suggestion{})
		return
	}
	res, err := c.Search(r.Context(), q)
	if err != nil {
		c.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, res)
}

func (c *Client) details(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.Error(w, http.StatusBadRequest, "invalid id")
		return
	}
	d, err := c.Details(r.Context(), chi.URLParam(r, "mediaType"), id)
	if err != nil {
		c.fail(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}
