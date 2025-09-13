# API Documentation

This document describes the API endpoints and functionality of the Custom HTTP Server.

## Base URL

```
http://localhost:42069
```

## Endpoints

### Welcome Page

**GET /** - Server information and available endpoints

**Response:**

- Status: `200 OK`
- Content-Type: `text/html`
- Body: HTML page with server information and available endpoints

**Example:**

```bash
curl http://localhost:42069/
```

### Error Demonstrations

#### Bad Request

**GET /yourproblem** - Demonstrates 400 Bad Request

**Response:**

- Status: `400 Bad Request`
- Content-Type: `text/html`
- Body: HTML error page

**Example:**

```bash
curl -v http://localhost:42069/yourproblem
```

#### Internal Server Error

**GET /myproblem** - Demonstrates 500 Internal Server Error

**Response:**

- Status: `500 Internal Server Error`
- Content-Type: `text/html`
- Body: HTML error page

**Example:**

```bash
curl -v http://localhost:42069/myproblem
```

### Media Streaming

#### Video Stream

**GET /video** - Streams sample video file

**Response:**

- Status: `200 OK`
- Content-Type: `video/mp4`
- Body: Binary video data

**Example:**

```bash
curl -o sample.mp4 http://localhost:42069/video
```

### HTTP Proxy

#### HTTPBin Proxy

**GET /httpbin/{path}** - Proxies requests to httpbin.org

**Parameters:**

- `path` (string): Path to append to httpbin.org base URL

**Response:**

- Status: `200 OK` (or error status from httpbin.org)
- Content-Type: `text/plain`
- Transfer-Encoding: `chunked`
- Body: Response from httpbin.org with chunked encoding

**Example:**

```bash
# Get JSON response
curl http://localhost:42069/httpbin/json

# Get headers
curl http://localhost:42069/httpbin/headers

# Get IP information
curl http://localhost:42069/httpbin/ip
```

## HTTP Methods

The server currently supports only **GET** requests. Other HTTP methods will return:

**Response:**

- Status: `405 Method Not Allowed`
- Content-Type: `text/html`
- Body: HTML error page

**Example:**

```bash
curl -X POST http://localhost:42069/
# Returns 405 Method Not Allowed
```

## Response Headers

### Standard Headers

All responses include these standard headers:

- `Content-Length`: Size of response body in bytes
- `Connection`: Always set to "close"
- `Content-Type`: MIME type of response content

### Chunked Transfer Encoding

The `/httpbin/*` endpoints use chunked transfer encoding with these additional headers:

- `Transfer-Encoding`: `chunked`
- `Trailer`: `X-Content-SHA256, X-Content-Length`

And these trailer headers:

- `X-Content-SHA256`: SHA256 hash of the complete response body
- `X-Content-Length`: Total length of the response body

## Error Handling

### Malformed Requests

If the server receives a malformed HTTP request, it responds with:

- Status: `400 Bad Request`
- Body: Empty (headers only)

### File Not Found

If the video file is not found:

- Status: `500 Internal Server Error`
- Content-Type: `text/plain`
- Body: "video not found"

### Proxy Errors

If the httpbin.org proxy fails:

- Status: `500 Internal Server Error`
- Content-Type: `text/html`
- Body: HTML error page

## Request Format

The server expects standard HTTP/1.1 request format:

```
GET /path HTTP/1.1\r\n
Host: localhost:42069\r\n
User-Agent: curl/7.68.0\r\n
Accept: */*\r\n
\r\n
```

## Response Format

The server returns standard HTTP/1.1 response format:

```
HTTP/1.1 200 OK\r\n
Content-Length: 1234\r\n
Content-Type: text/html\r\n
Connection: close\r\n
\r\n
<body content>
```

## Chunked Response Format

For chunked responses:

```
HTTP/1.1 200 OK\r\n
Transfer-Encoding: chunked\r\n
Content-Type: text/plain\r\n
Trailer: X-Content-SHA256, X-Content-Length\r\n
\r\n
<chunked body>
0\r\n
\r\n
X-Content-SHA256: <hash>\r\n
X-Content-Length: <length>\r\n
\r\n
```

## Testing

Use the provided test script to validate all endpoints:

```bash
./examples/test_server.sh
```

Or test individual endpoints with curl:

```bash
# Test welcome page
curl http://localhost:42069/

# Test error endpoints
curl -v http://localhost:42069/yourproblem
curl -v http://localhost:42069/myproblem

# Test video streaming
curl -o video.mp4 http://localhost:42069/video

# Test proxy
curl http://localhost:42069/httpbin/json
```

## Limitations

- Only supports GET requests
- No persistent connections (Connection: close)
- No HTTPS support
- Limited error handling
- No request body processing
- No query parameter parsing
- No cookie support
- No authentication

## Future Enhancements

- Support for POST, PUT, DELETE methods
- Query parameter parsing
- Request body processing
- Cookie support
- Authentication
- HTTPS support
- Persistent connections
- More comprehensive error handling
