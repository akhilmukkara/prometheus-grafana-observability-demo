package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	experimentsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "chaos_experiments_total",
			Help: "Total number of chaos experiments executed",
		},
		[]string{"experiment_type", "status"},
	)

	experimentsFailed = promauto.NewCounter(prometheus.CounterOpts{
		Name: "chaos_experiments_failed_total",
		Help: "Total number of failed chaos experiments",
	})

	experimentDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "chaos_experiment_duration_seconds",
			Help:    "Duration of chaos experiments in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"experiment_type"},
	)

	activeExperiments = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "chaos_experiments_active",
		Help: "Number of currently active chaos experiments",
	})

	systemHealth = promauto.NewGauge(prometheus.GaugeOpts{
		Name: "system_health_score",
		Help: "Overall system health score (0-100)",
	})
)

func main() {
	go simulateChaosExperiments()
	go simulateSystemMetrics()

	http.HandleFunc("/", handleHome)
	http.Handle("/metrics", promhttp.Handler())

	port := ":8080"
	fmt.Printf("🚀 Service starting on http://localhost%s\n", port)
	fmt.Printf("📊 Metrics: http://localhost%s/metrics\n", port)
	
	log.Fatal(http.ListenAndServe(port, nil))
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	html := `
	<html>
	<head><title>Chaos Engineering Demo</title></head>
	<body style="font-family: Arial; padding: 20px;">
		<h1>🔥 Prometheus Metrics Demo</h1>
		<h2>Endpoints:</h2>
		<ul>
			<li><a href="/metrics">/metrics</a> - Prometheus metrics</li>
		</ul>
		<h2>Metrics Exposed:</h2>
		<ul>
			<li><code>chaos_experiments_total</code> - Total experiments by type and status</li>
			<li><code>chaos_experiments_failed_total</code> - Failed experiments</li>
			<li><code>chaos_experiment_duration_seconds</code> - Experiment duration</li>
			<li><code>chaos_experiments_active</code> - Currently active</li>
			<li><code>system_health_score</code> - System health (0-100)</li>
		</ul>
		<p><strong>Grafana:</strong> <a href="http://localhost:3000">http://localhost:3000</a> (admin/admin)</p>
		<p><strong>Prometheus:</strong> <a href="http://localhost:9090">http://localhost:9090</a></p>
	</body>
	</html>
	`
	w.Header().Set("Content-Type", "text/html")
	w.Write([]byte(html))
}

func simulateChaosExperiments() {
	experimentTypes := []string{"pod-delete", "network-latency", "cpu-hog", "memory-stress", "disk-fill"}
	
	for {
		time.Sleep(time.Duration(rand.Intn(4)+1) * time.Second)
		
		expType := experimentTypes[rand.Intn(len(experimentTypes))]
		duration := time.Duration(rand.Intn(10)+1) * time.Second
		success := rand.Float32() > 0.15
		
		activeExperiments.Inc()
		time.Sleep(duration)
		activeExperiments.Dec()
		
		status := "success"
		if !success {
			status = "failed"
			experimentsFailed.Inc()
		}
		
		experimentsTotal.WithLabelValues(expType, status).Inc()
		experimentDuration.WithLabelValues(expType).Observe(duration.Seconds())
	}
}

func simulateSystemMetrics() {
	for {
		health := 70.0 + rand.Float64()*30.0
		systemHealth.Set(health)
		time.Sleep(5 * time.Second)
	}
}
