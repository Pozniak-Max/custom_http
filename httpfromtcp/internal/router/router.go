// Package router provides HTTP routing functionality for the custom HTTP server.
// It implements a simple but flexible routing system with middleware support.
package router

import (
	"strings"

	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/request"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/response"
)

// Route represents a single HTTP route with method, pattern, and handler.
type Route struct {
	Method  string
	Pattern string
	Handler Handler
}

// Handler is a function that handles HTTP requests.
type Handler func(w *response.Writer, req *request.Request, params map[string]string)

// Middleware is a function that processes requests before they reach the handler.
type Middleware func(w *response.Writer, req *request.Request, next func())

// Router manages routes and provides routing functionality.
type Router struct {
	routes      []Route
	middlewares []Middleware
	notFound    Handler
}

// NewRouter creates a new router instance.
func NewRouter() *Router {
	return &Router{
		routes:      make([]Route, 0),
		middlewares: make([]Middleware, 0),
		notFound:    defaultNotFoundHandler,
	}
}

// GET adds a GET route to the router.
func (r *Router) GET(pattern string, handler Handler) {
	r.addRoute("GET", pattern, handler)
}

// POST adds a POST route to the router.
func (r *Router) POST(pattern string, handler Handler) {
	r.addRoute("POST", pattern, handler)
}

// PUT adds a PUT route to the router.
func (r *Router) PUT(pattern string, handler Handler) {
	r.addRoute("PUT", pattern, handler)
}

// DELETE adds a DELETE route to the router.
func (r *Router) DELETE(pattern string, handler Handler) {
	r.addRoute("DELETE", pattern, handler)
}

// addRoute adds a route to the router.
func (r *Router) addRoute(method, pattern string, handler Handler) {
	r.routes = append(r.routes, Route{
		Method:  method,
		Pattern: pattern,
		Handler: handler,
	})
}

// Use adds middleware to the router.
func (r *Router) Use(middleware Middleware) {
	r.middlewares = append(r.middlewares, middleware)
}

// NotFound sets a custom 404 handler.
func (r *Router) NotFound(handler Handler) {
	r.notFound = handler
}

// ServeHTTP handles HTTP requests by routing them to appropriate handlers.
func (r *Router) ServeHTTP(w *response.Writer, req *request.Request) {
	// Apply middlewares
	for _, middleware := range r.middlewares {
		middleware(w, req, func() {})
	}

	// Find matching route
	route, params := r.findRoute(req.RequestLine.Method, req.RequestLine.RequestTarget)
	if route == nil {
		r.notFound(w, req, nil)
		return
	}

	// Execute handler
	route.Handler(w, req, params)
}

// findRoute finds a matching route for the given method and path.
func (r *Router) findRoute(method, path string) (*Route, map[string]string) {
	for _, route := range r.routes {
		if route.Method != method {
			continue
		}

		if params, match := matchPattern(route.Pattern, path); match {
			return &route, params
		}
	}
	return nil, nil
}

// matchPattern checks if a path matches a pattern and extracts parameters.
func matchPattern(pattern, path string) (map[string]string, bool) {
	patternParts := strings.Split(strings.Trim(pattern, "/"), "/")
	pathParts := strings.Split(strings.Trim(path, "/"), "/")

	if len(patternParts) != len(pathParts) {
		return nil, false
	}

	params := make(map[string]string)
	for i, part := range patternParts {
		if strings.HasPrefix(part, ":") {
			// Parameter
			paramName := part[1:]
			params[paramName] = pathParts[i]
		} else if part != pathParts[i] {
			// Static part doesn't match
			return nil, false
		}
	}

	return params, true
}

// defaultNotFoundHandler is the default 404 handler.
func defaultNotFoundHandler(w *response.Writer, req *request.Request, params map[string]string) {
	body := []byte(`<html>
<head>
	<title>404 Not Found</title>
	<style>
		body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
		.container { background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); text-align: center; }
		h1 { color: #d32f2f; }
	</style>
</head>
<body>
	<div class="container">
		<h1>404 Not Found</h1>
		<p>The requested resource <code>` + req.RequestLine.RequestTarget + `</code> was not found.</p>
		<p><a href="/">← Back to Home</a></p>
	</div>
</body>
</html>`)

	h := response.GetDefaultHeaders(len(body))
	h.Replace("Content-Type", "text/html")
	w.WriteStatusLine(response.StatusNotFound)
	w.WriteHeaders(*h)
	w.WriteBody(body)
}
