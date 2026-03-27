package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"

	"github.com/FletcherGibson/hookrelay/internal/events"
)

type API struct {
	store  events.Store
	logger *log.Logger
}

type createEventRequest struct {
	Topic   string          `json:"topic"`
	Payload json.RawMessage `json:"payload"`
}

type errorResponse struct {
	Error string `json:"error"`
}

func New(store events.Store, logger *log.Logger) API {
	return API{store: store, logger: logger}
}

func (a API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.handleHealth)
	mux.HandleFunc("GET /readyz", a.handleReady)
	mux.HandleFunc("GET /events", a.handleListEvents)
	mux.HandleFunc("POST /events", a.handleCreateEvent)
	mux.HandleFunc("GET /events/{id}", a.handleGetEvent)
	return mux
}

func (a API) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a API) handleReady(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ready"})
}

func (a API) handleListEvents(w http.ResponseWriter, r *http.Request) {
	items, err := a.store.List(r.Context())
	if err != nil {
		a.logger.Printf("list events: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to list events")
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{"events": items})
}

func (a API) handleCreateEvent(w http.ResponseWriter, r *http.Request) {
	var req createEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid json body")
		return
	}

	if err := validateCreateEventRequest(req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	event, err := a.store.Create(r.Context(), req.Topic, req.Payload)
	if err != nil {
		a.logger.Printf("create event: %v", err)
		writeError(w, http.StatusInternalServerError, "failed to create event")
		return
	}

	writeJSON(w, http.StatusCreated, event)
}

func (a API) handleGetEvent(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(r.PathValue("id"))
	if id == "" {
		writeError(w, http.StatusBadRequest, "event id is required")
		return
	}

	event, ok, err := a.store.Get(r.Context(), id)
	if err != nil {
		a.logger.Printf("get event %q: %v", id, err)
		writeError(w, http.StatusInternalServerError, "failed to load event")
		return
	}
	if !ok {
		writeError(w, http.StatusNotFound, "event not found")
		return
	}

	writeJSON(w, http.StatusOK, event)
}

func validateCreateEventRequest(req createEventRequest) error {
	if strings.TrimSpace(req.Topic) == "" {
		return errors.New("topic is required")
	}
	if len(req.Payload) == 0 {
		return errors.New("payload is required")
	}
	return nil
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Error: message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
