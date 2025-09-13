# Quick Start Guide

Get up and running with the Custom HTTP Server in under 5 minutes!

## 🚀 Quick Start

### 1. Clone and Run

```bash
# Clone the repository
git clone https://github.com/Pozniak-Max/custom_http.git
cd custom_http

# Install dependencies
go mod tidy

# Run the server
go run cmd/httpserver/main.go
```

### 2. Test the Server

Open a new terminal and test the server:

```bash
# Test the welcome page
curl http://localhost:42069/

# Test error endpoints
curl http://localhost:42069/yourproblem
curl http://localhost:42069/myproblem

# Test video streaming
curl -o sample.mp4 http://localhost:42069/video

# Test HTTP proxy
curl http://localhost:42069/httpbin/json
```

### 3. Run the Test Suite

```bash
# Run all tests
go test ./...

# Run with coverage
go test -v -cover ./...
```

## 🐳 Docker Quick Start

### Using Docker Compose

```bash
# Build and run with Docker Compose
docker-compose up --build

# Test the server
curl http://localhost:42069/
```

### Using Docker

```bash
# Build the image
docker build -t custom-http-server .

# Run the container
docker run -p 42069:42069 custom-http-server

# Test the server
curl http://localhost:42069/
```

## 🛠️ Development

### Using Make

```bash
# Install dependencies
make deps

# Build the server
make build

# Run the server
make run

# Run tests
make test

# Run linter
make lint

# Format code
make fmt
```

### Manual Development

```bash
# Install dependencies
go mod tidy

# Run tests
go test ./...

# Build binary
go build -o bin/httpserver cmd/httpserver/main.go

# Run binary
./bin/httpserver
```

## 🧪 Testing

### Automated Testing

```bash
# Run the test script
./examples/test_server.sh
```

### Manual Testing

```bash
# Test all endpoints
curl http://localhost:42069/
curl http://localhost:42069/yourproblem
curl http://localhost:42069/myproblem
curl http://localhost:42069/video
curl http://localhost:42069/httpbin/json

# Test with different methods
curl -X POST http://localhost:42069/
```

## 🔍 Debugging

### TCP Listener

For debugging raw HTTP requests:

```bash
# Run TCP listener
go run cmd/tcplistener/main.go

# In another terminal, send requests
curl http://localhost:42069/
```

### Verbose Output

```bash
# Run with verbose curl
curl -v http://localhost:42069/

# Check server logs
# Server logs are printed to stdout
```

## 📚 Next Steps

1. **Read the Documentation:**

   - [README.md](README.md) - Complete project overview
   - [API.md](docs/API.md) - API documentation
   - [CONTRIBUTING.md](CONTRIBUTING.md) - Contribution guidelines

2. **Explore the Code:**

   - `cmd/httpserver/main.go` - Main server application
   - `internal/server/` - Core server implementation
   - `internal/request/` - HTTP request parsing
   - `internal/response/` - HTTP response generation
   - `internal/headers/` - Header management

3. **Run Tests:**

   - `go test ./...` - Run all tests
   - `make test-coverage` - Run with coverage report

4. **Contribute:**
   - Fork the repository
   - Create a feature branch
   - Make your changes
   - Submit a pull request

## 🆘 Troubleshooting

### Common Issues

**Server won't start:**

- Check if port 42069 is already in use
- Ensure Go 1.24.4+ is installed
- Run `go mod tidy` to install dependencies

**Tests failing:**

- Run `go mod tidy`
- Check Go version compatibility
- Ensure all dependencies are installed

**Docker issues:**

- Ensure Docker is running
- Check port 42069 is available
- Try `docker-compose down` then `docker-compose up --build`

### Getting Help

- Check existing [Issues](https://github.com/Pozniak-Max/custom_http/issues)
- Create a new issue with detailed information
- Review the [Contributing Guide](CONTRIBUTING.md)

## 🎯 What's Next?

- Add support for more HTTP methods
- Implement HTTPS support
- Add authentication
- Improve error handling
- Add more test cases
- Optimize performance

---

**Happy coding!** 🚀
