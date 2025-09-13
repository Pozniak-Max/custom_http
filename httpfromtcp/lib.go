// Package httpfromtcp provides a custom HTTP server implementation built from scratch.
// This package can be used as a library to create custom HTTP servers with routing,
// middleware, and various utility functions.
package httpfromtcp

import (
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/router"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/server"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/utils"
)

// Server represents a custom HTTP server instance.
type Server struct {
	router *router.Router
	server *server.Server
	port   uint16
}

// NewServer creates a new HTTP server instance.
func NewServer(port uint16) *Server {
	return &Server{
		router: router.NewRouter(),
		port:   port,
	}
}

// Start starts the HTTP server.
func (s *Server) Start() error {
	server, err := server.Serve(s.port, s.router.ServeHTTP)
	if err != nil {
		return err
	}
	s.server = server
	return nil
}

// Stop stops the HTTP server.
func (s *Server) Stop() error {
	if s.server != nil {
		return s.server.Close()
	}
	return nil
}

// GET adds a GET route to the server.
func (s *Server) GET(pattern string, handler router.Handler) {
	s.router.GET(pattern, handler)
}

// POST adds a POST route to the server.
func (s *Server) POST(pattern string, handler router.Handler) {
	s.router.POST(pattern, handler)
}

// PUT adds a PUT route to the server.
func (s *Server) PUT(pattern string, handler router.Handler) {
	s.router.PUT(pattern, handler)
}

// DELETE adds a DELETE route to the server.
func (s *Server) DELETE(pattern string, handler router.Handler) {
	s.router.DELETE(pattern, handler)
}

// NotFound sets a custom 404 handler.
func (s *Server) NotFound(handler router.Handler) {
	s.router.NotFound(handler)
}

// Use adds middleware to the server.
func (s *Server) Use(middleware router.Middleware) {
	s.router.Use(middleware)
}

// Handler type alias for convenience.
type Handler = router.Handler

// Middleware type alias for convenience.
type Middleware = router.Middleware

// Utility functions for common operations
var (
	// WriteJSON writes a JSON response
	WriteJSON = utils.WriteJSON
	
	// WriteError writes an error JSON response
	WriteError = utils.WriteError
	
	// WriteSuccess writes a success JSON response
	WriteSuccess = utils.WriteSuccess
	
	// ParseQueryParams parses query parameters from a request
	ParseQueryParams = utils.ParseQueryParams
	
	// GetClientIP extracts the client IP from the request
	GetClientIP = utils.GetClientIP
	
	// GetUserAgent extracts the user agent from the request headers
	GetUserAgent = utils.GetUserAgent
	
	// GetContentType determines the content type based on file extension
	GetContentType = utils.GetContentType
	
	// ParseInt safely parses a string to an integer with a default value
	ParseInt = utils.ParseInt
	
	// ParseBool safely parses a string to a boolean with a default value
	ParseBool = utils.ParseBool
	
	// FormatBytes formats bytes into human-readable format
	FormatBytes = utils.FormatBytes
)

// Example usage:
//
//	package main
//
//	import (
//		"github.com/Pozniak-Max/custom_http/httpfromtcp"
//	)
//
//	func main() {
//		// Create server
//		s := httpfromtcp.NewServer(8080)
//
//		// Add routes
//		s.GET("/", func(w *response.Writer, req *request.Request, params map[string]string) {
//			httpfromtcp.WriteSuccess(w, map[string]string{
//				"message": "Hello from custom HTTP server!",
//			}, "Welcome")
//		})
//
//		s.GET("/api/status", func(w *response.Writer, req *request.Request, params map[string]string) {
//			httpfromtcp.WriteSuccess(w, map[string]string{
//				"status": "running",
//			}, "Server status")
//		})
//
//		// Start server
//		if err := s.Start(); err != nil {
//			panic(err)
//		}
//
//		// Server will run until stopped
//		defer s.Stop()
//	}
