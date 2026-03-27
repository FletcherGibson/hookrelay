package httpapi

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/FletcherGibson/hookrelay/internal/events"
)

func TestHealthEndpoints(t *testing.T) {
	api := newTestAPI()

	for _, path := range []string{"/healthz", "/readyz"} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()

		api.Routes().ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("%s returned status %d", path, rec.Code)
		}
	}
}

func TestCreateAndGetEvent(t *testing.T) {
	api := newTestAPI()

	createReq := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(`{"topic":"user.created","payload":{"id":"u_123"}}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()

	api.Routes().ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("create returned status %d, body=%s", createRec.Code, createRec.Body.String())
	}

	var created events.Event
	if err := json.NewDecoder(createRec.Body).Decode(&created); err != nil {
		t.Fatalf("decode created event: %v", err)
	}
	if created.ID == "" {
		t.Fatal("created event id should not be empty")
	}

	getReq := httptest.NewRequest(http.MethodGet, "/events/"+created.ID, nil)
	getRec := httptest.NewRecorder()

	api.Routes().ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("get returned status %d, body=%s", getRec.Code, getRec.Body.String())
	}
}

func TestListEvents(t *testing.T) {
	api := newTestAPI()

	for _, body := range []string{
		`{"topic":"user.created","payload":{"id":"u_123"}}`,
		`{"topic":"user.updated","payload":{"id":"u_456"}}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		api.Routes().ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create returned status %d, body=%s", rec.Code, rec.Body.String())
		}
	}

	listReq := httptest.NewRequest(http.MethodGet, "/events", nil)
	listRec := httptest.NewRecorder()
	api.Routes().ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("list returned status %d, body=%s", listRec.Code, listRec.Body.String())
	}

	var payload struct {
		Events []events.Event `json:"events"`
	}
	if err := json.NewDecoder(listRec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(payload.Events) != 2 {
		t.Fatalf("expected 2 events, got %d", len(payload.Events))
	}
}

func TestCreateEventValidation(t *testing.T) {
	api := newTestAPI()

	cases := []struct {
		name string
		body string
	}{
		{name: "invalid json", body: `{"topic":`},
		{name: "missing topic", body: `{"payload":{"id":"u_123"}}`},
		{name: "missing payload", body: `{"topic":"user.created"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/events", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			api.Routes().ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400, got %d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
}

func TestGetEventNotFound(t *testing.T) {
	api := newTestAPI()

	req := httptest.NewRequest(http.MethodGet, "/events/evt_missing", nil)
	rec := httptest.NewRecorder()

	api.Routes().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404, got %d", rec.Code)
	}
}

func newTestAPI() API {
	return New(events.NewMemoryStore(), log.New(io.Discard, "", 0))
}
