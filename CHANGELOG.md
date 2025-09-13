# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Comprehensive documentation and README
- GitHub Actions CI/CD pipeline
- Docker support with Dockerfile and docker-compose
- Makefile for easy development workflow
- Test script for server validation
- Contributing guidelines
- MIT License

### Changed

- Improved error handling and status code support
- Enhanced HTML responses with better styling
- Added comprehensive code comments and documentation
- Fixed chunked encoding bug in HTTP proxy
- Improved server shutdown with proper listener closure

### Fixed

- Critical bug in chunked encoding implementation
- Server Close() method now properly closes the listener
- Method validation for HTTP requests
- Error handling in request parsing

## [1.0.0] - 2024-12-19

### Added

- Initial release of Custom HTTP Server
- HTTP/1.1 request parsing with state machine
- Header parsing and management (RFC 7230 compliant)
- Response generation with status codes
- Chunked transfer encoding support
- Concurrent connection handling with goroutines
- Multiple endpoints for testing different scenarios
- HTTP proxy functionality to httpbin.org
- Video streaming capability
- Comprehensive test suite
- TCP listener for debugging raw HTTP requests

### Features

- **Server**: Custom HTTP server built from scratch using TCP
- **Request Parser**: State machine-based HTTP request parsing
- **Response Writer**: HTTP response generation with proper formatting
- **Headers**: RFC 7230 compliant header parsing and manipulation
- **Concurrency**: Goroutine-based connection handling
- **Testing**: Comprehensive test coverage with testify framework

### Endpoints

- `GET /` - Welcome page with server information
- `GET /yourproblem` - 400 Bad Request demonstration
- `GET /myproblem` - 500 Internal Server Error demonstration
- `GET /video` - Sample video streaming
- `GET /httpbin/*` - HTTP proxy with chunked encoding

### Technical Details

- Pure Go implementation without net/http dependency
- HTTP/1.1 protocol compliance
- Memory-efficient parsing with streaming support
- Error handling with appropriate HTTP status codes
- Educational focus on low-level HTTP implementation
