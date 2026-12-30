package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	JobsSubmitted = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "inference_jobs_submitted_total",
			Help: "Total Inference jobs submitted",
		},
	)

	JobsCompleted = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "inference_jobs_completed_total",
			Help: "Total Inference jobs completed",
		},
	)

	JobsFailed = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "inference_jobs_failed_total",
			Help: "Total Inference jobs Failed",
		},
	)

	ActiveJobs = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "inference_active_jobs",
			Help: "Total Active Jobs",
		},
	)

	ProcessingDuration = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name:    "inference_processing_duration_seconds",
			Help:    "Inference Processing Duration",
			Buckets: prometheus.DefBuckets,
		},
	)
)

func Init() {
	prometheus.MustRegister(
		JobsSubmitted,
		JobsCompleted,
		JobsFailed,
		ActiveJobs,
		ProcessingDuration,
	)
}
