package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type statusResponse struct {
	Running bool `json:"running"`
	Sent    int  `json:"sent"`
}

type startRequest struct {
	Count int `json:"count"`
}

type meterReadingRequest struct {
	AccountID      string    `json:"account_id"`
	MeterReadingID string    `json:"meter_reading_id"`
	Units          int       `json:"units"`
	OccurredAt     time.Time `json:"occurred_at"`
}

var (
	running atomic.Bool
	stop    atomic.Bool
	sent    atomic.Int64
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /status", handleStatus)
	mux.HandleFunc("POST /start", handleStart)
	mux.HandleFunc("POST /stop", handleStop)

	err := http.ListenAndServe(":8090", allowDemoPage(mux))
	if err != nil {
		fmt.Println(err)
	}
}

func allowDemoPage(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:8080")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(statusResponse{
		Running: running.Load(),
		Sent:    int(sent.Load()),
	})
}

func handleStart(w http.ResponseWriter, r *http.Request) {
	var req startRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Count < 1 {
		http.Error(w, "invalid count", http.StatusBadRequest)
		return
	}
	if !running.CompareAndSwap(false, true) {
		http.Error(w, "already running", http.StatusConflict)
		return
	}
	stop.Store(false)
	go sendCount(req.Count)
	w.WriteHeader(http.StatusAccepted)
}

func handleStop(w http.ResponseWriter, r *http.Request) {
	stop.Store(true)
	w.WriteHeader(http.StatusAccepted)
}

func sendCount(count int) {
	defer running.Store(false)

	const batchSize = 100
	now := time.Now().UTC()
	idBase := now.UnixNano()

	for start := 0; start < count; start += batchSize {
		if stop.Load() {
			return
		}
		end := min(start+batchSize, count)
		batch := make([]meterReadingRequest, end-start)
		for i := start; i < end; i++ {
			batch[i-start] = meterReadingRequest{
				AccountID:      "harbor-cafe",
				MeterReadingID: fmt.Sprintf("meter-harbor-1-burst-%d", idBase+int64(i)),
				Units:          1,
				OccurredAt:     now,
			}
		}
		if !postBatch(batch) {
			return
		}
		sent.Add(int64(len(batch)))
	}
}

func postBatch(batch []meterReadingRequest) bool {
	body, err := json.Marshal(batch)
	if err != nil {
		fmt.Println(err)
		return false
	}
	resp, err := http.Post(
		"http://localhost:8080/v1/meter-readings",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		fmt.Println(err)
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusAccepted {
		fmt.Println("api status", resp.StatusCode)
		return false
	}
	return true
}
