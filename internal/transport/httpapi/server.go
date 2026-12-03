package httpapi

import (
	"encoding/json"
	"net/http"

	"relay/internal/domain"
)

type Server struct{}

func NewServer() *Server {
	return &Server{}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("POST /v1/events", s.handleEvents)
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	var batch []EventRequest
	err := json.NewDecoder(r.Body).Decode(&batch)
	if err != nil || len(batch) == 0 {
		http.Error(w, "invalid batch", http.StatusBadRequest)
		return
	}
	events := make([]domain.Event, 0, len(batch))
	for _, item := range batch {
		if item.AccountID == "" || item.EventID == "" || item.Units < 1 || item.OccurredAt.IsZero() {
			http.Error(w, "invalid request", http.StatusBadRequest)
			return
		}
		events = append(events, domain.Event{
			AccountID:  item.AccountID,
			EventID:    item.EventID,
			Units:      item.Units,
			OccurredAt: item.OccurredAt,
		})
	}
	_ = events
	w.WriteHeader(http.StatusAccepted)
}
