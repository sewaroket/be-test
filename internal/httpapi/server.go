package httpapi

import (
    "encoding/json"
    "be_test/internal/model"
    "be_test/internal/store"
    "net/http"
    "strings"
)

type Server struct {
    store store.ItemStore
}

func NewServer(s store.ItemStore) http.Handler {
    srv := &Server{store: s}
    mux := http.NewServeMux()
    mux.HandleFunc("/health", srv.handleHealth)
    mux.HandleFunc("/items", srv.handleItems)
    mux.HandleFunc("/items/", srv.handleItemByID)
    return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, _ *http.Request) {
    writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleItems(w http.ResponseWriter, r *http.Request) {
    switch r.Method {
    case http.MethodGet:
        panic("TODO: implement list")
    case http.MethodPost:
        // Contoh decoding sudah disediakan untuk memandu kandidat.
        var req model.CreateItemRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request"})
            return
        }
        panic("TODO: call store.Create dan balikan 201/422")
    default:
        w.WriteHeader(http.StatusMethodNotAllowed)
    }
}

func (s *Server) handleItemByID(w http.ResponseWriter, r *http.Request) {
    id := strings.TrimPrefix(r.URL.Path, "/items/")
    if id == "" || strings.Contains(id, "/") {
        writeJSON(w, http.StatusNotFound, map[string]string{"error": "not_found"})
        return
    }
    switch r.Method {
    case http.MethodGet:
        panic("TODO: implement get by id")
    case http.MethodPut:
        var req model.UpdateItemRequest
        if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
            writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad_request"})
            return
        }
        panic("TODO: call store.Update dan balikan 200/404/422")
    case http.MethodDelete:
        panic("TODO: call store.Delete dan balikan 204/404")
    default:
        w.WriteHeader(http.StatusMethodNotAllowed)
    }
}

func writeJSON(w http.ResponseWriter, status int, v any) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(status)
    _ = json.NewEncoder(w).Encode(v)
}