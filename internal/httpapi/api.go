package httpapi

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/alanweb7/hermes-api-go/internal/model"
	"github.com/alanweb7/hermes-api-go/internal/service"
	"github.com/alanweb7/hermes-api-go/internal/store"
)

type API struct {
	Store   *store.MemoryStore
	Service *service.ResponseService
	APIKey  string
}

func (a *API) Router() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", a.handleHealth)
	mux.HandleFunc("/v1/sessions", a.auth(a.handleCreateSession))
	mux.HandleFunc("/v1/responses", a.auth(a.handleCreateResponse))
	mux.HandleFunc("/v1/responses/", a.auth(a.handleGetResponse))
	return mux
}

func (a *API) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (a *API) handleCreateSession(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var req model.CreateSessionRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	id := req.ID
	if id == "" {
		id = "sess_" + itoa(time.Now().UnixNano())
	}
	sess := model.Session{ID: id, Object: "session", Created: time.Now().Unix()}
	a.Store.CreateSession(sess)
	writeJSON(w, http.StatusCreated, sess)
}

func (a *API) handleCreateResponse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}

	var req model.CreateResponseRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if strings.TrimSpace(req.Input) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "input is required"})
		return
	}
	if strings.TrimSpace(req.Model) == "" {
		req.Model = "hermes-1"
	}
	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode == "" {
		mode = "command"
	}
	if mode != "command" && mode != "chat" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "mode must be 'command' or 'chat'"})
		return
	}
	sessionID := strings.TrimSpace(req.SessionID)
	if sessionID == "" {
		sessionID = "sess_" + itoa(time.Now().UnixNano())
		a.Store.CreateSession(model.Session{ID: sessionID, Object: "session", Created: time.Now().Unix()})
	} else if !a.Store.HasSession(sessionID) {
		a.Store.CreateSession(model.Session{ID: sessionID, Object: "session", Created: time.Now().Unix()})
	}

	effectiveInput := req.Input
	if mode == "chat" {
		effectiveInput = "chat:" + strings.TrimSpace(req.Input)
	}

	id := "resp_" + itoa(time.Now().UnixNano())
	cb := service.ResolveCallback(req.CallbackURL, a.Service.DefaultCallback)
	resp := model.Response{
		ID:          id,
		Object:      "response",
		Model:       req.Model,
		Mode:        mode,
		Input:       effectiveInput,
		Status:      model.StatusQueued,
		SessionID:   sessionID,
		Created:     time.Now().Unix(),
		CallbackURL: cb,
		Metadata:    req.Metadata,
	}
	a.Store.CreateResponse(resp)
	a.Service.Enqueue(model.QueueItem{ResponseID: id, CreatedAt: time.Now()})
	if cb != "" {
		a.Service.EmitQueued(resp)
	}

	writeJSON(w, http.StatusAccepted, resp)
}

func (a *API) handleGetResponse(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/v1/responses/")
	if id == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing response id"})
		return
	}
	resp, err := a.Store.GetResponse(id)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "response not found"})
		return
	}
	writeJSON(w, http.StatusOK, resp)
}

func (a *API) auth(next http.HandlerFunc) http.HandlerFunc {
	if strings.TrimSpace(a.APIKey) == "" {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		h := r.Header.Get("Authorization")
		if !strings.HasPrefix(h, "Bearer ") || strings.TrimSpace(strings.TrimPrefix(h, "Bearer ")) != a.APIKey {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		next(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}
