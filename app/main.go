package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"os"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	requestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"path", "status"},
	)

	requestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: []float64{0.01, 0.05, 0.1, 0.2, 0.3, 0.5, 1.0, 2.0},
		},
		[]string{"path"},
	)

	// Chaos flags (can be toggled via API)
	chaosErrorRate   int64 = 0  // percentage 0-100
	chaosLatencyMs   int64 = 0  // additional latency in ms
	chaosCPUBurn     int64 = 0  // 1 = burn CPU
)

func instrumentHandler(path string, handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Apply chaos latency
		if latency := atomic.LoadInt64(&chaosLatencyMs); latency > 0 {
			time.Sleep(time.Duration(latency) * time.Millisecond)
		}

		// Apply chaos CPU burn
		if atomic.LoadInt64(&chaosCPUBurn) == 1 {
			deadline := time.Now().Add(100 * time.Millisecond)
			for time.Now().Before(deadline) {
				_ = rand.Float64() * rand.Float64()
			}
		}

		// Apply chaos error rate
		if errRate := atomic.LoadInt64(&chaosErrorRate); errRate > 0 {
			if rand.Intn(100) < int(errRate) {
				requestsTotal.WithLabelValues(path, "500").Inc()
				requestDuration.WithLabelValues(path).Observe(time.Since(start).Seconds())
				http.Error(w, "chaos: random error", http.StatusInternalServerError)
				return
			}
		}

		// Wrap response writer to capture status
		wrapped := &statusRecorder{ResponseWriter: w, status: 200}
		handler(wrapped, r)

		duration := time.Since(start).Seconds()
		requestsTotal.WithLabelValues(path, strconv.Itoa(wrapped.status)).Inc()
		requestDuration.WithLabelValues(path).Observe(duration)
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func healthzHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "ok")
}

func itemsHandler(w http.ResponseWriter, r *http.Request) {
	// Manual slow/error injection via query params (for demo)
	if r.URL.Query().Get("slow") == "1" {
		time.Sleep(500 * time.Millisecond)
	}
	if r.URL.Query().Get("error") == "1" {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Simulate some work
	time.Sleep(time.Duration(10+rand.Intn(40)) * time.Millisecond)

	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintln(w, `{"items": ["item1", "item2", "item3"], "status": "ok"}`)
}

// Chaos control endpoints
func chaosHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		if v := r.URL.Query().Get("error_rate"); v != "" {
			if rate, err := strconv.ParseInt(v, 10, 64); err == nil && rate >= 0 && rate <= 100 {
				atomic.StoreInt64(&chaosErrorRate, rate)
				log.Printf("Chaos: error_rate set to %d%%", rate)
			}
		}
		if v := r.URL.Query().Get("latency_ms"); v != "" {
			if ms, err := strconv.ParseInt(v, 10, 64); err == nil && ms >= 0 {
				atomic.StoreInt64(&chaosLatencyMs, ms)
				log.Printf("Chaos: latency set to %dms", ms)
			}
		}
		if v := r.URL.Query().Get("cpu_burn"); v != "" {
			if burn, err := strconv.ParseInt(v, 10, 64); err == nil {
				atomic.StoreInt64(&chaosCPUBurn, burn)
				log.Printf("Chaos: cpu_burn set to %d", burn)
			}
		}
		fmt.Fprintln(w, "chaos settings updated")
		return
	}

	// GET: show current settings
	fmt.Fprintf(w, "error_rate: %d%%\nlatency_ms: %d\ncpu_burn: %d\n",
		atomic.LoadInt64(&chaosErrorRate),
		atomic.LoadInt64(&chaosLatencyMs),
		atomic.LoadInt64(&chaosCPUBurn))
}

func chaosResetHandler(w http.ResponseWriter, r *http.Request) {
	atomic.StoreInt64(&chaosErrorRate, 0)
	atomic.StoreInt64(&chaosLatencyMs, 0)
	atomic.StoreInt64(&chaosCPUBurn, 0)
	log.Println("Chaos: all settings reset")
	fmt.Fprintln(w, "chaos settings reset")
}

// CORS middleware
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	rand.Seed(time.Now().UnixNano())

	mux := http.NewServeMux()

	// Application endpoints
	mux.HandleFunc("/healthz", instrumentHandler("/healthz", healthzHandler))
	mux.HandleFunc("/items", instrumentHandler("/items", itemsHandler))

	// Chaos control endpoints
	mux.HandleFunc("/chaos", chaosHandler)
	mux.HandleFunc("/chaos/reset", chaosResetHandler)

	// Prometheus metrics endpoint
	mux.Handle("/metrics", promhttp.Handler())

	port := "8080"
	if p := os.Getenv("PORT"); p != "" {
		port = p
	}

	// Wrap with CORS middleware
	handler := corsMiddleware(mux)

	log.Printf("SRE Demo API listening on :%s", port)
	log.Printf("Endpoints: /healthz, /items, /metrics, /chaos, /chaos/reset")
	log.Fatal(http.ListenAndServe(":"+port, handler))
}
