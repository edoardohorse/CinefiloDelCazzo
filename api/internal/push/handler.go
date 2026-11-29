package push

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/cinefilodelcazzo/api/internal/auth"
	"github.com/cinefilodelcazzo/api/internal/httpx"
)

// Handler serves /api/push/*. A nil Job (no VAPID keys) answers 503.
type Handler struct {
	Store     Store
	Job       *Job
	PublicKey string
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/push/key", h.key)
	r.Post("/push/subscribe", h.subscribe)
	r.Delete("/push/subscribe", h.unsubscribe)
	r.Post("/push/test", h.test)
}

func owner(r *http.Request) string { return auth.FromContext(r.Context()).Username }

func (h *Handler) enabled(w http.ResponseWriter) bool {
	if h.Job == nil {
		httpx.Error(w, http.StatusServiceUnavailable, "notifiche non configurate (VAPID)")
		return false
	}
	return true
}

func (h *Handler) key(w http.ResponseWriter, r *http.Request) {
	if h.enabled(w) {
		httpx.JSON(w, http.StatusOK, map[string]string{"publicKey": h.PublicKey})
	}
}

func (h *Handler) subscribe(w http.ResponseWriter, r *http.Request) {
	if !h.enabled(w) {
		return
	}
	var s Subscription
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&s); err != nil ||
		!strings.HasPrefix(s.Endpoint, "https://") || s.Keys.P256dh == "" || s.Keys.Auth == "" {
		httpx.Error(w, http.StatusBadRequest, "iscrizione non valida")
		return
	}
	if err := h.Store.Subscribe(r.Context(), owner(r), s); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) unsubscribe(w http.ResponseWriter, r *http.Request) {
	var s Subscription
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10)).Decode(&s); err != nil || s.Endpoint == "" {
		httpx.Error(w, http.StatusBadRequest, "endpoint mancante")
		return
	}
	if err := h.Store.Unsubscribe(r.Context(), owner(r), s.Endpoint); err != nil {
		httpx.Error(w, http.StatusInternalServerError, "internal error")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) test(w http.ResponseWriter, r *http.Request) {
	if !h.enabled(w) {
		return
	}
	if err := h.Job.Test(r.Context(), owner(r)); err != nil {
		httpx.Error(w, http.StatusBadGateway, "invio non riuscito: "+err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
