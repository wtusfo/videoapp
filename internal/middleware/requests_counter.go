package middleware

import (
	"net/http"
	"strconv"

	"github.com/prometheus/client_golang/prometheus"
)

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(status int) {
	rw.status = status
	rw.ResponseWriter.WriteHeader(status)
}

type RequestsCounter struct {
	cv *prometheus.CounterVec
}

func NewRequestsCounter(cv *prometheus.CounterVec) *RequestsCounter {
	return &RequestsCounter{cv: cv}
}

func (m *RequestsCounter) Handle(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rw := &responseWriter{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(rw, r)
		m.cv.WithLabelValues(strconv.Itoa(rw.status)).Inc()
	})
}
