package middleware

import (
	"log"
	"net/http"
	"time"
)

// responseWriter wraps http.ResponseWriter to capture status code
// Learning: We need to capture the status code for logging
type responseWriter struct {
	http.ResponseWriter
	statusCode int
	written    bool
}

// WriteHeader captures the status code
func (rw *responseWriter) WriteHeader(code int) {
	if !rw.written {
		rw.statusCode = code
		rw.written = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

// Write ensures we capture status code even if WriteHeader isn't called explicitly
func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.written {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}

// LoggerMiddleware logs HTTP requests
// Learning: Observability is crucial for production systems
type LoggerMiddleware struct {
	logger *log.Logger
}

// NewLoggerMiddleware creates a new logger middleware
func NewLoggerMiddleware(logger *log.Logger) *LoggerMiddleware {
	return &LoggerMiddleware{
		logger: logger,
	}
}

// Log is middleware that logs all HTTP requests
// Learning: Captures method, path, status, and duration
//
// Example usage:
//
//	handler := loggerMiddleware.Log(myHandler)
func (m *LoggerMiddleware) Log(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Learning: Record start time
		start := time.Now()
		
		// Wrap response writer to capture status code
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}
		
		// Call next handler
		next.ServeHTTP(wrapped, r)
		
		// Learning: Calculate duration
		duration := time.Since(start)
		
		// Learning: Log request details
		m.logger.Printf(
			"%s %s %d %v %s",
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
			duration,
			r.RemoteAddr,
		)
	})
}

// LogWithFields logs with additional fields (structured logging)
// Learning: In production, use structured logging (JSON) for easier parsing
func (m *LoggerMiddleware) LogWithFields(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		wrapped := &responseWriter{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}
		
		next.ServeHTTP(wrapped, r)
		
		duration := time.Since(start)
		
		// Learning: Structured log format (in production, use JSON)
		m.logger.Printf(
			"method=%s path=%s status=%d duration=%v ip=%s user_agent=%s",
			r.Method,
			r.URL.Path,
			wrapped.statusCode,
			duration,
			r.RemoteAddr,
			r.UserAgent(),
		)
	})
}

