package middleware

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func ErrorHandler() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Create a response writer wrapper to capture errors
			wrapped := &errorResponseWriter{ResponseWriter: w}

			// Call next handler
			next.ServeHTTP(wrapped, r)

			// If an error occurred, format the response
			if wrapped.error != nil {
				// Get request ID from context
				requestID := r.Context().Value(RequestIDKey)
				if requestID == nil {
					requestID = "unknown"
				}

				// Create error response
				errorResp := map[string]interface{}{
					"error":      wrapped.error.Error(),
					"request_id": requestID,
				}

				// Set content type and status
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(wrapped.statusCode)

				// Write error response
				json.NewEncoder(w).Encode(errorResp)
			}
		})
	}
}

// errorResponseWriter wraps http.ResponseWriter to capture errors
type errorResponseWriter struct {
	http.ResponseWriter
	error      error
	statusCode int
}

func (erw *errorResponseWriter) WriteHeader(code int) {
	erw.statusCode = code
	erw.ResponseWriter.WriteHeader(code)
}

func (erw *errorResponseWriter) Write(data []byte) (int, error) {
	// If this is an error response, capture it
	if erw.statusCode >= 400 {
		erw.error = fmt.Errorf("HTTP %d: %s", erw.statusCode, string(data))
	}
	return erw.ResponseWriter.Write(data)
} 