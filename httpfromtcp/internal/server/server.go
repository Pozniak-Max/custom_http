// Package server provides a custom HTTP server implementation built from scratch using TCP connections.
// It implements HTTP/1.1 protocol parsing and response generation without relying on Go's standard net/http package.
package server

import (
	"fmt"
	"io"
	"net"

	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/request"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/response"
)

// HandlerError represents an error that occurred during request handling
// with an associated HTTP status code.
type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

// Handler is a function type that handles HTTP requests.
// It receives a response writer and the parsed request.
type Handler func(w *response.Writer, req *request.Request)

// Server represents an HTTP server instance.
type Server struct {
	closed   bool
	handler  Handler
	listener net.Listener
}

// runConnection handles a single client connection.
// It parses the HTTP request and calls the registered handler.
func runConnection(s *Server, conn io.ReadWriteCloser) {
	defer conn.Close()

	responseWriter := response.NewWriter(conn)
	r, err := request.RequestFromReader(conn)
	if err != nil {
		// Send 400 Bad Request for malformed requests
		responseWriter.WriteStatusLine(response.StatusBadRequest)
		responseWriter.WriteHeaders(*response.GetDefaultHeaders(0))
		return
	}
	s.handler(responseWriter, r)
}

// runServer is the main server loop that accepts incoming connections.
// Each connection is handled in a separate goroutine.
func runServer(s *Server, listener net.Listener) {
	for {
		conn, err := listener.Accept()

		if s.closed {
			return
		}

		if err != nil {
			return
		}
		go runConnection(s, conn)
	}
}

// Serve starts a new HTTP server on the specified port with the given handler.
// Returns a Server instance that can be used to control the server lifecycle.
func Serve(port uint16, handler Handler) (*Server, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}
	server := &Server{
		closed:   false,
		handler:  handler,
		listener: listener,
	}
	go runServer(server, listener)

	return server, nil
}

// Close gracefully shuts down the server by closing the listener.
func (s *Server) Close() error {
	s.closed = true
	return s.listener.Close()
}