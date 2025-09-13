# Custom HTTP Server

A custom HTTP/1.1 server implementation built from scratch in Go, without using the standard `net/http` package. This project demonstrates low-level HTTP protocol implementation, TCP connection handling, and request/response parsing.

## 🚀 Features

### Core HTTP Implementation

- **Pure HTTP/1.1 Implementation**: Built from scratch using raw TCP connections
- **Request Parsing**: State machine-based HTTP request parser
- **Header Management**: RFC 7230 compliant header parsing and manipulation
- **Response Generation**: Custom response writer with status codes and headers
- **Chunked Transfer Encoding**: Support for chunked responses with trailers
- **Concurrent Handling**: Goroutine-based connection handling
- **Error Handling**: Comprehensive error handling with appropriate HTTP status codes

### Advanced Features

- **JSON API**: Full JSON API with standardized response format
- **Routing System**: Flexible routing with path parameters and middleware support
- **Static File Serving**: Built-in static file serving with proper MIME types
- **HTTP Proxy**: Proxy requests to external services with chunked encoding
- **Utility Functions**: URL encoding/decoding, hashing, base64 encoding
- **Interactive Demo**: Web-based demo page for testing all endpoints
- **Library Interface**: Easy-to-use library for creating custom HTTP servers
- **Health Checks**: Built-in health check and monitoring endpoints

## 📁 Project Structure

```
custom_http/
├── cmd/
│   ├── httpserver/          # Main HTTP server application
│   └── tcplistener/         # TCP listener for debugging
├── internal/
│   ├── headers/             # HTTP header parsing and management
│   ├── middleware/          # Middleware functions
│   ├── request/             # HTTP request parsing
│   ├── response/            # HTTP response generation
│   ├── router/              # HTTP routing system
│   ├── server/              # Core server implementation
│   └── utils/               # Utility functions
├── examples/
│   └── simple_server/       # Example library usage
├── assets/                  # Static assets (sample video)
├── lib.go                   # Library interface
└── README.md
```

## 🛠️ Installation & Usage

### Prerequisites

- Go 1.24.4 or later
- Git

### Building and Running

1. **Clone the repository:**

   ```bash
   git clone https://github.com/Pozniak-Max/custom_http.git
   cd custom_http
   ```

2. **Install dependencies:**

   ```bash
   go mod tidy
   ```

3. **Run the HTTP server:**

   ```bash
   go run cmd/httpserver/main.go
   ```

4. **Test the server:**
   ```bash
   curl http://localhost:42069/api/status
   ```

### Available Endpoints

#### 🏠 Main Pages

| Endpoint    | Description                   | Status Code |
| ----------- | ----------------------------- | ----------- |
| `GET /`     | Welcome page with server info | 200         |
| `GET /demo` | Interactive demo page         | 200         |

#### 📊 API Endpoints

| Endpoint                | Description                             | Status Code |
| ----------------------- | --------------------------------------- | ----------- |
| `GET /api/status`       | Server status information               | 200         |
| `GET /api/time`         | Current server time in multiple formats | 200         |
| `GET /api/info`         | Request and server information          | 200         |
| `GET /api/headers`      | Request headers                         | 200         |
| `GET/POST /api/echo`    | Echo request data                       | 200         |
| `GET /api/ip`           | Client IP information                   | 200         |
| `GET /api/user-agent`   | User agent information                  | 200         |
| `GET /api/random`       | Generate random data                    | 200         |
| `GET /api/hash/:text`   | SHA256 hash of text                     | 200         |
| `GET /api/base64/:text` | Base64 encoding of text                 | 200         |

#### 🏥 Health & Status

| Endpoint      | Description       | Status Code |
| ------------- | ----------------- | ----------- |
| `GET /health` | Health check      | 200         |
| `GET /ping`   | Ping endpoint     | 200         |
| `GET /status` | Server statistics | 200         |

#### 📁 Static Content

| Endpoint               | Description               | Status Code |
| ---------------------- | ------------------------- | ----------- |
| `GET /video`           | Streams sample video file | 200         |
| `GET /files/:filename` | Static file serving       | 200         |

#### ⚠️ Error Demonstrations

| Endpoint         | Description                   | Status Code |
| ---------------- | ----------------------------- | ----------- |
| `GET /error/400` | Demonstrates 400 Bad Request  | 400         |
| `GET /error/404` | Demonstrates 404 Not Found    | 404         |
| `GET /error/500` | Demonstrates 500 Server Error | 500         |

#### 🔧 Utility Endpoints

| Endpoint                         | Description           | Status Code |
| -------------------------------- | --------------------- | ----------- |
| `GET /utils/url-decode/:encoded` | URL decode text       | 200         |
| `GET /utils/url-encode/:text`    | URL encode text       | 200         |
| `GET /utils/json-pretty`         | Pretty formatted JSON | 200         |

#### 🌐 HTTP Proxy

| Endpoint                   | Description                     | Status Code |
| -------------------------- | ------------------------------- | ----------- |
| `GET /proxy/httpbin/*path` | Proxies requests to httpbin.org | 200         |

#### 📊 System Information

| Endpoint            | Description        | Status Code |
| ------------------- | ------------------ | ----------- |
| `GET /system/info`  | System information | 200         |
| `GET /system/stats` | System statistics  | 200         |

## 📚 Library Usage

The project can be used as a library to create custom HTTP servers:

```go
package main

import (
	"github.com/Pozniak-Max/custom_http/httpfromtcp"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/request"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/response"
)

func main() {
	// Create server
	s := httpfromtcp.NewServer(8080)

	// Add routes
	s.GET("/", func(w *response.Writer, req *request.Request, params map[string]string) {
		httpfromtcp.WriteSuccess(w, map[string]string{
			"message": "Hello from custom HTTP server!",
		}, "Welcome")
	})

	s.GET("/api/status", func(w *response.Writer, req *request.Request, params map[string]string) {
		httpfromtcp.WriteSuccess(w, map[string]string{
			"status": "running",
		}, "Server status")
	})

	// Start server
	s.Start()
	defer s.Stop()
}
```

### Library Features

- **Easy Routing**: Simple GET/POST/PUT/DELETE route registration
- **Path Parameters**: Support for `:param` style path parameters
- **JSON Responses**: Built-in JSON response utilities
- **Middleware Support**: Extensible middleware system
- **Static Files**: Built-in static file serving
- **Error Handling**: Comprehensive error response utilities

## 🔧 Architecture

### Core Components

#### 1. Server (`internal/server/`)

- **TCP Listener**: Accepts incoming connections on specified port
- **Connection Handler**: Manages individual client connections
- **Goroutine Pool**: Each connection handled in separate goroutine

#### 2. Request Parser (`internal/request/`)

- **State Machine**: Parses HTTP requests using finite state machine
- **Request Line**: Extracts method, target, and HTTP version
- **Headers**: Parses and validates HTTP headers
- **Body**: Handles request body based on Content-Length

#### 3. Response Writer (`internal/response/`)

- **Status Codes**: Supports common HTTP status codes
- **Header Management**: Writes HTTP headers to response
- **Body Writing**: Handles response body writing
- **Chunked Encoding**: Implements chunked transfer encoding

#### 4. Headers (`internal/headers/`)

- **RFC 7230 Compliance**: Follows HTTP header specification
- **Case Insensitive**: Headers stored in lowercase
- **Token Validation**: Validates header field names
- **Multiple Values**: Supports comma-separated header values

## 🧪 Testing

Run the test suite:

```bash
go test ./...
```

### Test Coverage

- **Header Parsing**: Valid and invalid header formats
- **Request Parsing**: Various HTTP request formats
- **Token Validation**: Header name validation
- **Edge Cases**: Malformed requests and error conditions

## 📊 Performance

The server is designed for educational purposes and demonstrates:

- **Low-level TCP handling**
- **HTTP protocol implementation**
- **Concurrent request processing**
- **Memory-efficient parsing**

## 🔍 Debugging

Use the TCP listener for debugging raw HTTP requests:

```bash
go run cmd/tcplistener/main.go
```

This will show the raw HTTP request parsing in action.

## 🎯 Learning Objectives

This project demonstrates:

1. **HTTP Protocol Understanding**: Deep dive into HTTP/1.1 specification
2. **TCP Socket Programming**: Low-level network programming
3. **State Machine Design**: Parser state management
4. **Concurrent Programming**: Goroutine-based connection handling
5. **Error Handling**: Robust error management strategies
6. **Testing**: Comprehensive test coverage

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- HTTP/1.1 specification (RFC 7230, RFC 7231)
- Go standard library documentation
- Community feedback and contributions

## 📚 Further Reading

- [HTTP/1.1 Specification (RFC 7230)](https://tools.ietf.org/html/rfc7230)
- [HTTP/1.1 Semantics (RFC 7231)](https://tools.ietf.org/html/rfc7231)
- [Go Network Programming](https://golang.org/pkg/net/)
- [Concurrency in Go](https://golang.org/doc/effective_go.html#concurrency)

---

**Note**: This is an educational project. For production use, consider using Go's standard `net/http` package or other mature HTTP server implementations.
