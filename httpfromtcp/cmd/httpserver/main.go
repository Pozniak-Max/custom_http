package main

import (
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/headers"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/request"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/response"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/router"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/server"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/utils"
)

func toStr(bytes []byte) string {
	out := ""
	for _, b := range bytes {
		out += fmt.Sprintf("%0x", b)
	}
	return out 
}

const port = 42069

// setupRoutes configures all the routes for the server
func setupRoutes(r *router.Router) {
	// API Routes
	r.GET("/api/status", apiStatusHandler)
	r.GET("/api/time", apiTimeHandler)
	r.GET("/api/info", apiInfoHandler)
	r.GET("/api/headers", apiHeadersHandler)
	r.GET("/api/echo", apiEchoHandler)
	r.POST("/api/echo", apiEchoHandler)
	r.GET("/api/ip", apiIPHandler)
	r.GET("/api/user-agent", apiUserAgentHandler)
	r.GET("/api/random", apiRandomHandler)
	r.GET("/api/hash/:text", apiHashHandler)
	r.GET("/api/base64/:text", apiBase64Handler)
	
	// Health and Status Routes
	r.GET("/health", healthHandler)
	r.GET("/ping", pingHandler)
	r.GET("/status", statusHandler)
	
	// Static Content Routes
	r.GET("/", homeHandler)
	r.GET("/demo", demoHandler)
	r.GET("/video", videoHandler)
	r.GET("/files/:filename", staticFileHandler)
	
	// Error Demonstration Routes
	r.GET("/error/400", error400Handler)
	r.GET("/error/404", error404Handler)
	r.GET("/error/500", error500Handler)
	
	// HTTP Proxy Routes
	r.GET("/proxy/httpbin/*path", httpbinProxyHandler)
	r.GET("/proxy/httpbin", httpbinProxyHandler)
	
	// Utility Routes
	r.GET("/utils/url-decode/:encoded", urlDecodeHandler)
	r.GET("/utils/url-encode/:text", urlEncodeHandler)
	r.GET("/utils/json-pretty", jsonPrettyHandler)
	
	// System Information Routes
	r.GET("/system/info", systemInfoHandler)
	r.GET("/system/stats", systemStatsHandler)
}

// API Handlers
func apiStatusHandler(w *response.Writer, req *request.Request, params map[string]string) {
	status := map[string]interface{}{
		"server": "Custom HTTP Server",
		"version": "1.0.0",
		"status": "running",
		"uptime": "unknown", // Could be implemented with server start time
		"timestamp": time.Now().Format(time.RFC3339),
	}
	utils.WriteSuccess(w, status, "Server is running")
}

func apiTimeHandler(w *response.Writer, req *request.Request, params map[string]string) {
	timeData := map[string]interface{}{
		"unix": time.Now().Unix(),
		"rfc3339": time.Now().Format(time.RFC3339),
		"rfc1123": time.Now().Format(time.RFC1123),
		"iso8601": time.Now().Format("2006-01-02T15:04:05Z07:00"),
		"timezone": time.Now().Location().String(),
	}
	utils.WriteSuccess(w, timeData, "Current server time")
}

func apiInfoHandler(w *response.Writer, req *request.Request, params map[string]string) {
	info := map[string]interface{}{
		"server": map[string]string{
			"name": "Custom HTTP Server",
			"version": "1.0.0",
			"language": "Go",
		},
		"request": map[string]interface{}{
			"method": req.RequestLine.Method,
			"path": req.RequestLine.RequestTarget,
			"version": req.RequestLine.HttpVersion,
			"user_agent": utils.GetUserAgent(req),
			"client_ip": utils.GetClientIP(req),
		},
		"headers": func() map[string]string {
			headers := make(map[string]string)
			req.Headers.ForEach(func(name, value string) {
				headers[name] = value
			})
			return headers
		}(),
	}
	utils.WriteSuccess(w, info, "Request information")
}

func apiHeadersHandler(w *response.Writer, req *request.Request, params map[string]string) {
	headers := make(map[string]string)
	req.Headers.ForEach(func(name, value string) {
		headers[name] = value
	})
	utils.WriteSuccess(w, headers, "Request headers")
}

func apiEchoHandler(w *response.Writer, req *request.Request, params map[string]string) {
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
		"body": req.Body,
		"query": utils.ParseQueryParams(req),
	}
	utils.WriteSuccess(w, echoData, "Echo request data")
}

func apiIPHandler(w *response.Writer, req *request.Request, params map[string]string) {
	ipData := map[string]string{
		"ip": utils.GetClientIP(req),
		"user_agent": utils.GetUserAgent(req),
	}
	utils.WriteSuccess(w, ipData, "Client information")
}

func apiUserAgentHandler(w *response.Writer, req *request.Request, params map[string]string) {
	userAgent := utils.GetUserAgent(req)
	utils.WriteSuccess(w, map[string]string{"user_agent": userAgent}, "User agent information")
}

func apiRandomHandler(w *response.Writer, req *request.Request, params map[string]string) {
	randomData := map[string]interface{}{
		"number": time.Now().UnixNano() % 1000,
		"string": fmt.Sprintf("random_%d", time.Now().UnixNano()%10000),
		"uuid": fmt.Sprintf("%x-%x-%x", time.Now().Unix(), time.Now().UnixNano()%1000, time.Now().UnixNano()%10000),
	}
	utils.WriteSuccess(w, randomData, "Random data")
}

func apiHashHandler(w *response.Writer, req *request.Request, params map[string]string) {
	text := params["text"]
	if text == "" {
		utils.WriteError(w, response.StatusBadRequest, "Text parameter is required")
		return
	}
	
	hash := sha256.Sum256([]byte(text))
	hashData := map[string]string{
		"text": text,
		"sha256": fmt.Sprintf("%x", hash),
		"sha256_hex": toStr(hash[:]),
	}
	utils.WriteSuccess(w, hashData, "SHA256 hash of text")
}

func apiBase64Handler(w *response.Writer, req *request.Request, params map[string]string) {
	text := params["text"]
	if text == "" {
		utils.WriteError(w, response.StatusBadRequest, "Text parameter is required")
		return
	}
	
	encoded := base64.StdEncoding.EncodeToString([]byte(text))
	base64Data := map[string]string{
		"original": text,
		"base64": encoded,
	}
	utils.WriteSuccess(w, base64Data, "Base64 encoding")
}

// Health and Status Handlers
func healthHandler(w *response.Writer, req *request.Request, params map[string]string) {
	health := map[string]interface{}{
		"status": "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
		"uptime": "unknown",
	}
	utils.WriteSuccess(w, health, "Health check")
}

func pingHandler(w *response.Writer, req *request.Request, params map[string]string) {
	pong := map[string]string{
		"message": "pong",
		"timestamp": time.Now().Format(time.RFC3339),
	}
	utils.WriteSuccess(w, pong, "Ping response")
}

func statusHandler(w *response.Writer, req *request.Request, params map[string]string) {
	status := map[string]interface{}{
		"server": "Custom HTTP Server",
		"version": "1.0.0",
		"status": "running",
		"endpoints": map[string]interface{}{
			"total": 25,
			"api": 12,
			"static": 4,
			"utility": 6,
			"system": 3,
		},
	}
	utils.WriteSuccess(w, status, "Server status")
}

// Static Content Handlers
func homeHandler(w *response.Writer, req *request.Request, params map[string]string) {
	body := respond200()
	h := response.GetDefaultHeaders(len(body))
	h.Replace("Content-Type", "text/html")
	w.WriteStatusLine(response.StatusOk)
	w.WriteHeaders(*h)
	w.WriteBody(body)
}

func demoHandler(w *response.Writer, req *request.Request, params map[string]string) {
	demoHTML := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Custom HTTP Server Demo</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 0; padding: 20px; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
        .container { max-width: 1200px; margin: 0 auto; background: white; padding: 30px; border-radius: 12px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); }
        .section { margin: 30px 0; padding: 20px; border: 1px solid #ddd; border-radius: 8px; }
        .endpoint { margin: 10px 0; padding: 10px; background: #f8f9fa; border-radius: 6px; }
        .method { display: inline-block; padding: 2px 8px; border-radius: 4px; font-weight: bold; margin-right: 10px; }
        .get { background: #28a745; color: white; }
        .post { background: #007bff; color: white; }
        h1 { color: #2e7d32; text-align: center; }
        h2 { color: #495057; border-bottom: 2px solid #dee2e6; padding-bottom: 10px; }
        code { background: #f1f3f4; padding: 2px 6px; border-radius: 4px; }
        .test-btn { background: #007bff; color: white; border: none; padding: 8px 16px; border-radius: 4px; cursor: pointer; margin: 5px; }
        .test-btn:hover { background: #0056b3; }
    </style>
</head>
<body>
    <div class="container">
        <h1>🚀 Custom HTTP Server Demo</h1>
        <p>This page demonstrates the capabilities of the custom HTTP server built from scratch in Go.</p>
        
        <div class="section">
            <h2>📊 API Endpoints</h2>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/api/status</code> - Server status information
                <button class="test-btn" onclick="testEndpoint('/api/status')">Test</button>
            </div>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/api/time</code> - Current server time
                <button class="test-btn" onclick="testEndpoint('/api/time')">Test</button>
            </div>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/api/info</code> - Request information
                <button class="test-btn" onclick="testEndpoint('/api/info')">Test</button>
            </div>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/api/headers</code> - Request headers
                <button class="test-btn" onclick="testEndpoint('/api/headers')">Test</button>
            </div>
            <div class="endpoint">
                <span class="method get">GET</span>
                <span class="method post">POST</span>
                <code>/api/echo</code> - Echo request data
                <button class="test-btn" onclick="testEndpoint('/api/echo')">Test</button>
            </div>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/api/random</code> - Generate random data
                <button class="test-btn" onclick="testEndpoint('/api/random')">Test</button>
            </div>
        </div>

        <div class="section">
            <h2>🔧 Utility Endpoints</h2>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/api/hash/hello</code> - SHA256 hash
                <button class="test-btn" onclick="testEndpoint('/api/hash/hello')">Test</button>
            </div>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/api/base64/hello</code> - Base64 encoding
                <button class="test-btn" onclick="testEndpoint('/api/base64/hello')">Test</button>
            </div>
        </div>

        <div class="section">
            <h2>🏥 Health & Status</h2>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/health</code> - Health check
                <button class="test-btn" onclick="testEndpoint('/health')">Test</button>
            </div>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/ping</code> - Ping endpoint
                <button class="test-btn" onclick="testEndpoint('/ping')">Test</button>
            </div>
        </div>

        <div class="section">
            <h2>📁 Static Content</h2>
            <div class="endpoint">
                <span class="method get">GET</span>
                <code>/video</code> - Sample video file
                <button class="test-btn" onclick="testEndpoint('/video')">Test</button>
            </div>
        </div>

        <div id="result" style="margin-top: 20px; padding: 15px; background: #f8f9fa; border-radius: 6px; display: none;">
            <h3>Response:</h3>
            <pre id="response-content"></pre>
        </div>
    </div>

    <script>
        async function testEndpoint(endpoint) {
            const resultDiv = document.getElementById('result');
            const contentDiv = document.getElementById('response-content');
            
            resultDiv.style.display = 'block';
            contentDiv.textContent = 'Loading...';
            
            try {
                const response = await fetch(endpoint);
                const data = await response.text();
                contentDiv.textContent = data;
            } catch (error) {
                contentDiv.textContent = 'Error: ' + error.message;
            }
        }
    </script>
</body>
</html>`
	
	h := response.GetDefaultHeaders(len(demoHTML))
	h.Replace("Content-Type", "text/html")
	w.WriteStatusLine(response.StatusOk)
	w.WriteHeaders(*h)
	w.WriteBody([]byte(demoHTML))
}

func videoHandler(w *response.Writer, req *request.Request, params map[string]string) {
	f, err := os.ReadFile("assets/sample.mp4")
	if err != nil {
		utils.WriteError(w, response.StatusInternalServerError, "Video file not found")
		return
	}
	
	h := response.GetDefaultHeaders(len(f))
	h.Replace("Content-Type", "video/mp4")
	w.WriteStatusLine(response.StatusOk)
	w.WriteHeaders(*h)
	w.WriteBody(f)
}

func staticFileHandler(w *response.Writer, req *request.Request, params map[string]string) {
	filename := params["filename"]
	if filename == "" {
		utils.WriteError(w, response.StatusBadRequest, "Filename parameter is required")
		return
	}
	
	// Security check - prevent directory traversal
	if strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		utils.WriteError(w, response.StatusBadRequest, "Invalid filename")
		return
	}
	
	filepath := "assets/" + filename
	content, err := os.ReadFile(filepath)
	if err != nil {
		utils.WriteError(w, response.StatusNotFound, "File not found")
		return
	}
	
	contentType := utils.GetContentType(filename)
	h := response.GetDefaultHeaders(len(content))
	h.Replace("Content-Type", contentType)
	w.WriteStatusLine(response.StatusOk)
	w.WriteHeaders(*h)
	w.WriteBody(content)
}

// Error Handlers
func error400Handler(w *response.Writer, req *request.Request, params map[string]string) {
	utils.WriteError(w, response.StatusBadRequest, "This is a demonstration of a 400 Bad Request error")
}

func error404Handler(w *response.Writer, req *request.Request, params map[string]string) {
	utils.WriteError(w, response.StatusNotFound, "This is a demonstration of a 404 Not Found error")
}

func error500Handler(w *response.Writer, req *request.Request, params map[string]string) {
	utils.WriteError(w, response.StatusInternalServerError, "This is a demonstration of a 500 Internal Server Error")
}

// HTTP Proxy Handler
func httpbinProxyHandler(w *response.Writer, req *request.Request, params map[string]string) {
	path := params["path"]
	if path == "" {
		path = "get"
	}
	
	target := "https://httpbin.org/" + path
	res, err := http.Get(target)
	if err != nil {
		utils.WriteError(w, response.StatusInternalServerError, "Failed to proxy request")
		return
	}
	defer res.Body.Close()
	
	w.WriteStatusLine(response.StatusOk)
	
	h := response.GetDefaultHeaders(0)
	h.Delete("Content-length")
	h.Set("transfer-encoding", "chunked")
	h.Replace("content-type", "application/json")
	h.Set("Trailer", "X-Content-SHA256")
	h.Set("Trailer", "X-Content-Length")
	w.WriteHeaders(*h)
	
	fullBody := []byte{}
	
	for {
		data := make([]byte, 32)
		n, err := res.Body.Read(data)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
		}
		fullBody = append(fullBody, data[:n]...)
		
		w.WriteBody([]byte(fmt.Sprintf("%x\r\n", n)))
		w.WriteBody(data[:n])
		w.WriteBody([]byte("\r\n"))
	}
	w.WriteBody([]byte("0\r\n\r\n"))
	trailers := headers.NewHeaders()
	out := sha256.Sum256(fullBody)
	trailers.Set("X-Content-SHA256", toStr(out[:]))
	trailers.Set("X-Content-Length", fmt.Sprintf("%d", len(fullBody)))
	w.WriteHeaders(*trailers)
}

// Utility Handlers
func urlDecodeHandler(w *response.Writer, req *request.Request, params map[string]string) {
	encoded := params["encoded"]
	if encoded == "" {
		utils.WriteError(w, response.StatusBadRequest, "Encoded parameter is required")
		return
	}
	
	decoded, err := url.QueryUnescape(encoded)
	if err != nil {
		utils.WriteError(w, response.StatusBadRequest, "Invalid URL encoding")
		return
	}
	
	utils.WriteSuccess(w, map[string]string{
		"encoded": encoded,
		"decoded": decoded,
	}, "URL decoded")
}

func urlEncodeHandler(w *response.Writer, req *request.Request, params map[string]string) {
	text := params["text"]
	if text == "" {
		utils.WriteError(w, response.StatusBadRequest, "Text parameter is required")
		return
	}
	
	encoded := url.QueryEscape(text)
	utils.WriteSuccess(w, map[string]string{
		"original": text,
		"encoded": encoded,
	}, "URL encoded")
}

func jsonPrettyHandler(w *response.Writer, req *request.Request, params map[string]string) {
	sampleJSON := map[string]interface{}{
		"name": "Custom HTTP Server",
		"version": "1.0.0",
		"features": []string{"HTTP/1.1", "JSON API", "Static Files", "Proxy"},
		"timestamp": time.Now().Format(time.RFC3339),
	}
	
	utils.WriteSuccess(w, sampleJSON, "Pretty formatted JSON")
}

// System Information Handlers
func systemInfoHandler(w *response.Writer, req *request.Request, params map[string]string) {
	info := map[string]interface{}{
		"server": "Custom HTTP Server",
		"version": "1.0.0",
		"language": "Go",
		"architecture": "Custom HTTP/1.1 implementation",
		"features": []string{
			"HTTP/1.1 Protocol",
			"Request Parsing",
			"Response Generation",
			"Header Management",
			"Chunked Encoding",
			"Concurrent Connections",
			"JSON API",
			"Static File Serving",
			"HTTP Proxy",
		},
	}
	utils.WriteSuccess(w, info, "System information")
}

func systemStatsHandler(w *response.Writer, req *request.Request, params map[string]string) {
	stats := map[string]interface{}{
		"endpoints": map[string]int{
			"api": 12,
			"static": 4,
			"utility": 6,
			"system": 3,
			"total": 25,
		},
		"supported_methods": []string{"GET", "POST"},
		"supported_features": []string{
			"JSON Responses",
			"Static File Serving",
			"HTTP Proxy",
			"Error Handling",
			"Chunked Encoding",
		},
		"timestamp": time.Now().Format(time.RFC3339),
	}
	utils.WriteSuccess(w, stats, "System statistics")
}

func respond400() []byte {
	return []byte(`<html>
  <head>
    <title>400 Bad Request</title>
    <style>
      body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
      .container { background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
      h1 { color: #d32f2f; }
    </style>
  </head>
  <body>
    <div class="container">
      <h1>400 Bad Request</h1>
      <p>Your request honestly kinda sucked.</p>
    </div>
  </body>
</html>`)
}

func respond500() []byte {
	return []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
    <style>
      body { font-family: Arial, sans-serif; margin: 40px; background: #f5f5f5; }
      .container { background: white; padding: 20px; border-radius: 8px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
      h1 { color: #d32f2f; }
    </style>
  </head>
  <body>
    <div class="container">
      <h1>Internal Server Error</h1>
      <p>Okay, you know what? This one is on me.</p>
    </div>
  </body>
</html>`)
}

func respond200() []byte {
	return []byte(`<html>
  <head>
    <title>200 OK - Custom HTTP Server</title>
    <style>
      body { font-family: Arial, sans-serif; margin: 40px; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
      .container { background: white; padding: 30px; border-radius: 12px; box-shadow: 0 4px 6px rgba(0,0,0,0.1); text-align: center; }
      h1 { color: #2e7d32; margin-bottom: 20px; }
      p { color: #666; font-size: 18px; }
      .features { margin-top: 30px; text-align: left; }
      .feature { margin: 10px 0; padding: 10px; background: #f8f9fa; border-radius: 6px; }
    </style>
  </head>
  <body>
    <div class="container">
      <h1>🚀 Success!</h1>
      <p>Your request was an absolute banger.</p>
      <div class="features">
        <h3>Available Endpoints:</h3>
        <div class="feature"><strong>GET /</strong> - This welcome page</div>
        <div class="feature"><strong>GET /yourproblem</strong> - 400 Bad Request</div>
        <div class="feature"><strong>GET /myproblem</strong> - 500 Internal Server Error</div>
        <div class="feature"><strong>GET /video</strong> - Stream sample video</div>
        <div class="feature"><strong>GET /httpbin/*</strong> - Proxy to httpbin.org</div>
      </div>
    </div>
  </body>
</html>`)
}

func main() {
	// Create router
	r := router.NewRouter()
	
	// Set up routes
	setupRoutes(r)
	
	// Start server
	server, err := server.Serve(port, r.ServeHTTP)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}