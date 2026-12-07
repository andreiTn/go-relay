package httpapi

import (
	"github.com/prometheus/client_golang/prometheus"
)

func registerMetrics(store Store, accepted func() int) {
	prometheus.MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "relay_meter_readings_accepted",
			Help: "Meter readings this API process has published.",
		},
		func() float64 { return float64(accepted()) },
	))
	prometheus.MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "relay_meter_readings_stored",
			Help: "Meter readings stored in Postgres.",
		},
		func() float64 {
			n, err := store.CountMeterReadings()
			if err != nil {
				return -1
			}
			return float64(n)
		},
	))
	prometheus.MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "relay_duplicates",
			Help: "Duplicate meter readings the worker skipped.",
		},
		func() float64 {
			n, err := store.CountDuplicates()
			if err != nil {
				return -1
			}
			return float64(n)
		},
	))
	prometheus.MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "relay_worker_in_flight",
			Help: "Meter readings the worker is handling now.",
		},
		func() float64 {
			n, err := store.CountInFlight()
			if err != nil {
				return -1
			}
			return float64(n)
		},
	))
	prometheus.MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "relay_statements_pending",
			Help: "Statements still pending.",
		},
		func() float64 {
			n, err := store.CountStatements("pending")
			if err != nil {
				return -1
			}
			return float64(n)
		},
	))
	prometheus.MustRegister(prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "relay_statements_ready",
			Help: "Statements marked ready.",
		},
		func() float64 {
			n, err := store.CountStatements("ready")
			if err != nil {
				return -1
			}
			return float64(n)
		},
	))
}
