package httpapi

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"relay/internal/app"
	"relay/internal/domain"
)

type Server struct {
	publish           func(domain.Event) error
	ready             func() error
	stored            func() (int, error)
	accepted          func() int
	duplicates        func() (int, error)
	inFlight          func() (int, error)
	lastError         func() (string, error)
	createStatement   func(accountID string, start, end time.Time) (string, error)
	getStatement      func(id string) (domain.Statement, error)
	publishStatement  func(id string) error
	statementsPending func() (int, error)
	statementsReady   func() (int, error)
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

//go:embed demo.html
var demoPage embed.FS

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
	duplicates func() (int, error),
	inFlight func() (int, error),
	lastError func() (string, error),
	createStatement func(accountID string, start, end time.Time) (string, error),
	getStatement func(id string) (domain.Statement, error),
	publishStatement func(id string) error,
	statementsPending func() (int, error),
	statementsReady func() (int, error),
) *Server {
	return &Server{
		publish:           publish,
		ready:             ready,
		stored:            stored,
		accepted:          accepted,
		duplicates:        duplicates,
		inFlight:          inFlight,
		lastError:         lastError,
		createStatement:   createStatement,
		getStatement:      getStatement,
		publishStatement:  publishStatement,
		statementsPending: statementsPending,
		statementsReady:   statementsReady,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)

	mux.HandleFunc("GET /demo", s.handleDemo)

	mux.HandleFunc("POST /v1/events", s.handleEvents)
	mux.HandleFunc("GET /v1/stats", s.handleStats)

	mux.HandleFunc("POST /v1/statements", s.handleStatements)
	mux.HandleFunc("GET /v1/statements/{id}", s.handleStatement)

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

	inFlight, err := s.inFlight()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	lastError, err := s.lastError()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	duplicates, err := s.duplicates()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	pending, err := s.statementsPending()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	readyCount, err := s.statementsReady()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(StatsResponse{
		EventsStored:      n,
		EventsAccepted:    s.accepted(),
		Duplicates:        duplicates,
		WorkerInFlight:    inFlight,
		LastError:         lastError,
		StatementsPending: pending,
		StatementsReady:   readyCount,
	})
}

func (s *Server) handleDemo(w http.ResponseWriter, r *http.Request) {
	b, err := demoPage.ReadFile("demo.html")
	if err != nil {
		http.Error(w, "demo page missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(b)
}

func (s *Server) handleStatements(w http.ResponseWriter, r *http.Request) {
	var req StatementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid statement", http.StatusBadRequest)
		return
	}
	if req.AccountID == "" || req.WindowStart.IsZero() || !req.WindowEnd.After(req.WindowStart) {
		http.Error(w, "invalid statement", http.StatusBadRequest)
		return
	}

	id, err := s.createStatement(req.AccountID, req.WindowStart, req.WindowEnd)
	if err != nil {
		http.Error(w, "invalid statement", http.StatusBadRequest)
		return
	}

	if err := s.publishStatement(id); err != nil {
		http.Error(w, "publish failed", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(StatementResponse{ID: id, Status: "pending"})
}

func (s *Server) handleStatement(w http.ResponseWriter, r *http.Request) {
	sment, err := s.getStatement(r.PathValue("id"))
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(StatementView{
		ID:         sment.ID,
		AccountID:  sment.AccountID,
		Status:     sment.Status,
		Units:      sment.Units,
		TotalCents: sment.TotalCents,
	})
}
