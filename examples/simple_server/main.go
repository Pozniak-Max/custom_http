package main

import (
	"time"

	"github.com/Pozniak-Max/custom_http/httpfromtcp"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/request"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/response"
)

func main() {
	// Create a new server on port 8080
	s := httpfromtcp.NewServer(8080)

	// Add a simple home route
	s.GET("/", func(w *response.Writer, req *request.Request, params map[string]string) {
		httpfromtcp.WriteSuccess(w, map[string]string{
			"message": "Hello from Custom HTTP Server Library!",
			"version": "1.0.0",
		}, "Welcome")
	})

	// Add a status endpoint
	s.GET("/status", func(w *response.Writer, req *request.Request, params map[string]string) {
		status := map[string]interface{}{
			"server": "Custom HTTP Server Library",
			"status": "running",
			"uptime": "unknown",
			"timestamp": time.Now().Format(time.RFC3339),
		}
		httpfromtcp.WriteSuccess(w, status, "Server status")
	})

	// Add a user info endpoint with path parameter
	s.GET("/user/:id", func(w *response.Writer, req *request.Request, params map[string]string) {
		userID := params["id"]
		user := map[string]interface{}{
			"id": userID,
			"name": "User " + userID,
			"email": "user" + userID + "@example.com",
			"created_at": time.Now().Format(time.RFC3339),
		}
		httpfromtcp.WriteSuccess(w, user, "User information")
	})

	// Add an echo endpoint that works with both GET and POST
	s.GET("/echo", func(w *response.Writer, req *request.Request, params map[string]string) {
		echoData := map[string]interface{}{
			"method": req.RequestLine.Method,
			"path": req.RequestLine.RequestTarget,
			"headers": func() map[string]string {
				headers := make(map[string]string)
				req.Headers.ForEach(func(name, value string) {
					headers[name] = value
				})
				return headers
			}(),
			"query": httpfromtcp.ParseQueryParams(req),
			"body": req.Body,
		}
		httpfromtcp.WriteSuccess(w, echoData, "Echo request data")
	})

	s.POST("/echo", func(w *response.Writer, req *request.Request, params map[string]string) {
		// Same handler as GET /echo
		echoData := map[string]interface{}{
			"method": req.RequestLine.Method,
			"path": req.RequestLine.RequestTarget,
			"headers": func() map[string]string {
				headers := make(map[string]string)
				req.Headers.ForEach(func(name, value string) {
					headers[name] = value
				})
				return headers
			}(),
			"query": httpfromtcp.ParseQueryParams(req),
			"body": req.Body,
		}
		httpfromtcp.WriteSuccess(w, echoData, "Echo request data")
	})

	// Add a custom 404 handler
	s.NotFound(func(w *response.Writer, req *request.Request, params map[string]string) {
		httpfromtcp.WriteError(w, response.StatusNotFound, "The requested resource was not found")
	})

	// Start the server
	if err := s.Start(); err != nil {
		panic(err)
	}

	// Server will run until stopped
	defer s.Stop()
}
