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

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Store is what the handlers read and write. postgres.Store satisfies it.
type Store interface {
	CountMeterReadings() (int, error)
	CountDuplicates() (int, error)
	CountInFlight() (int, error)
	LastError() (string, error)
	CountStatements(status string) (int, error)
	CreateStatement(accountID string, start, end time.Time) (string, error)
	GetStatement(id string) (domain.Statement, error)
}

// Publisher sends work to the broker. Readiness and the accepted counter stay outside it.
type Publisher interface {
	PublishMeterReading(domain.MeterReading) error
	PublishStatement(id string) error
}

type Server struct {
	store     Store
	publish   Publisher
	ready     func() error
	accepted  func() int
	sign      func(key string) (string, error)
	demoToken string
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
	store Store,
	publish Publisher,
	ready func() error,
	accepted func() int,
	sign func(key string) (string, error),
	demoToken string,
) *Server {
	registerMetrics(store, accepted)

	return &Server{
		store:     store,
		publish:   publish,
		ready:     ready,
		accepted:  accepted,
		sign:      sign,
		demoToken: demoToken,
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.handleHealth)
	mux.HandleFunc("GET /readyz", s.handleReady)

	mux.HandleFunc("GET /demo", s.handleDemo)

	mux.HandleFunc("POST /v1/meter-readings", s.handleMeterReadings)
	mux.HandleFunc("GET /v1/stats", s.handleStats)

	mux.HandleFunc("POST /v1/statements", s.handleStatements)
	mux.HandleFunc("GET /v1/statements/{id}", s.handleStatement)
	mux.HandleFunc("GET /v1/statements/{id}/download", s.handleDownload)

	mux.Handle("GET /metrics", promhttp.Handler())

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

func (s *Server) handleMeterReadings(w http.ResponseWriter, r *http.Request) {
	var batch []MeterReadingRequest
	err := json.NewDecoder(r.Body).Decode(&batch)
	if err != nil {
		http.Error(w, "invalid batch", http.StatusBadRequest)
		return
	}
	meterReadings := make([]domain.MeterReading, 0, len(batch))
	for _, item := range batch {
		meterReadings = append(meterReadings, domain.MeterReading{
			AccountID:      item.AccountID,
			MeterReadingID: item.MeterReadingID,
			Units:          item.Units,
			OccurredAt:     item.OccurredAt,
		})
	}

	err = app.Accept(meterReadings, s.publish.PublishMeterReading)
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
	n, err := s.store.CountMeterReadings()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	inFlight, err := s.store.CountInFlight()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	lastError, err := s.store.LastError()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	duplicates, err := s.store.CountDuplicates()
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	pending, err := s.store.CountStatements("pending")
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	readyCount, err := s.store.CountStatements("ready")
	if err != nil {
		http.Error(w, "stats failed", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(StatsResponse{
		MeterReadingsStored:   n,
		MeterReadingsAccepted: s.accepted(),
		Duplicates:            duplicates,
		WorkerInFlight:        inFlight,
		LastError:             lastError,
		StatementsPending:     pending,
		StatementsReady:       readyCount,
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

	id, err := s.store.CreateStatement(req.AccountID, req.WindowStart, req.WindowEnd)
	if err != nil {
		http.Error(w, "invalid statement", http.StatusBadRequest)
		return
	}

	if err := s.publish.PublishStatement(id); err != nil {
		http.Error(w, "publish failed", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(StatementResponse{ID: id, Status: "pending"})
}

func (s *Server) handleStatement(w http.ResponseWriter, r *http.Request) {
	sment, err := s.store.GetStatement(r.PathValue("id"))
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

func (s *Server) handleDownload(w http.ResponseWriter, r *http.Request) {
	if r.URL.Query().Get("token") != s.demoToken {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	statement, err := s.store.GetStatement(r.PathValue("id"))
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	if statement.Status != "ready" {
		http.Error(w, "not ready", http.StatusConflict)
		return
	}

	url, err := s.sign(statement.ID)
	if err != nil {
		http.Error(w, "sign failed", http.StatusServiceUnavailable)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(url + "\n"))
}
