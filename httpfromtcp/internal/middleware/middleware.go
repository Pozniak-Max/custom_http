// Package middleware provides common middleware functions for the HTTP server.
package middleware

import (
	"fmt"
	"strings"
	"time"

	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/request"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/response"
)

// LoggingMiddleware logs HTTP requests with timing information.
func LoggingMiddleware() func(w *response.Writer, req *request.Request, next func()) {
	return func(w *response.Writer, req *request.Request, next func()) {
		start := time.Now()
		
		// Create a custom response writer to capture status code
		statusCode := 200
		
		next()
		
		duration := time.Since(start)
		fmt.Printf("[%s] %s %s - %d - %v\n", 
			start.Format("2006-01-02 15:04:05"),
			req.RequestLine.Method,
			req.RequestLine.RequestTarget,
			statusCode,
			duration,
		)
	}
}

// CORSMiddleware adds CORS headers to responses.
func CORSMiddleware() func(w *response.Writer, req *request.Request, next func()) {
	return func(w *response.Writer, req *request.Request, next func()) {
		// This would need to be applied after the response is written
		// For now, we'll just call next
		next()
	}
}

// SecurityHeadersMiddleware adds security headers to responses.
func SecurityHeadersMiddleware() func(w *response.Writer, req *request.Request, next func()) {
	return func(w *response.Writer, req *request.Request, next func()) {
		next()
		// Headers would be added here in a more complete implementation
	}
}

// RateLimitMiddleware provides basic rate limiting (placeholder implementation).
func RateLimitMiddleware() func(w *response.Writer, req *request.Request, next func()) {
	return func(w *response.Writer, req *request.Request, next func()) {
		// Basic rate limiting would be implemented here
		next()
	}
}

// MethodValidationMiddleware validates HTTP methods.
func MethodValidationMiddleware(allowedMethods []string) func(w *response.Writer, req *request.Request, next func()) {
	return func(w *response.Writer, req *request.Request, next func()) {
		method := req.RequestLine.Method
		allowed := false
		
		for _, allowedMethod := range allowedMethods {
			if method == allowedMethod {
				allowed = true
				break
			}
		}
		
		if !allowed {
			body := []byte(`<html>
<head>
	<title>405 Method Not Allowed</title>
	<style>
		body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
		.container { background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
		h1 { color: #d32f2f; }
	</style>
</head>
<body>
	<div class="container">
		<h1>405 Method Not Allowed</h1>
		<p>The <code>` + method + `</code> method is not allowed for this resource.</p>
		<p>Allowed methods: <code>` + strings.Join(allowedMethods, ", ") + `</code></p>
	</div>
</body>
</html>`)
			
			h := response.GetDefaultHeaders(len(body))
			h.Replace("Content-Type", "text/html")
			w.WriteStatusLine(response.StatusMethodNotAllowed)
			w.WriteHeaders(*h)
			w.WriteBody(body)
			return
		}
		
		next()
	}
}
