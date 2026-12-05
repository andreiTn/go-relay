package httpapi

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"relay/internal/app"
	"relay/internal/domain"
)

type Server struct {
	publish  func(domain.Event) error
	ready    func() error
	stored   func() (int, error)
	accepted func() int
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("x-Request-Id")
		if id == "" {
			var b [16]byte
			rand.Read(b[:])
			id = hex.EncodeToString(b[:])
		}
		w.Header().Set("X-Request-Id", id)

		sw := &statusWriter{ResponseWriter: w}
		next.ServeHTTP(sw, r)

		slog.Info("request",
			"request_id", id,
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
		)
	})
}

func NewServer(
	publish func(domain.Event) error,
	ready func() error,
	stored func() (int, error),
	accepted func() int,
) *Server {
	return &Server{
		publish:  publish,
		ready:    ready,
		stored:   stored,
		accepted: accepted,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)
	mux.HandleFunc("POST /v1/events", s.handleEvents)
	mux.HandleFunc("GET /v1/stats", s.handleStats)

	return logRequests(mux)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
}

func (s *Server) handleReady(w http.ResponseWriter, r *http.Request) {
	if err := s.ready(); err != nil {
		slog.Info("not ready", "err", err)
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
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

	err = app.Accept(events, s.publish)
	if errors.Is(err, app.ErrInvalid) {
		http.Error(w, "invalid batch", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, "publish failed", http.StatusServiceUnavailable)
		return
	}

	w.WriteHeader(http.StatusAccepted)
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	n, err := s.stored()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(StatsResponse{
		EventsStored:   n,
		EventsAccepted: s.accepted(),
	})
}
