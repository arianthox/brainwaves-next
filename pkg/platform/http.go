package platform

import (
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{Name: "brainwaves_http_requests_total", Help: "Total HTTP requests"},
		[]string{"service", "path", "method", "status"},
	)
	httpLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{Name: "brainwaves_http_latency_ms", Help: "HTTP request latency in ms"},
		[]string{"service", "path", "method"},
	)
)

func init() {
	prometheus.MustRegister(httpRequests, httpLatency)
}

func MetricsHandler() http.Handler {
	return promhttp.Handler()
}

func Correlation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cid := r.Header.Get("x-correlation-id")
		if cid == "" {
			cid = uuid.NewString()
		}
		w.Header().Set("x-correlation-id", cid)
		r.Header.Set("x-correlation-id", cid)
		next.ServeHTTP(w, r)
	})
}

func AccessLog(service string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rw, r)
		d := time.Since(start)
		httpRequests.WithLabelValues(service, r.URL.Path, r.Method, itoa(rw.status)).Inc()
		httpLatency.WithLabelValues(service, r.URL.Path, r.Method).Observe(float64(d.Milliseconds()))
		log.Printf("service=%s method=%s path=%s status=%d duration_ms=%d correlation_id=%s",
			service, r.Method, r.URL.Path, rw.status, d.Milliseconds(), r.Header.Get("x-correlation-id"))
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func itoa(v int) string {
	return http.StatusText(v)
}
