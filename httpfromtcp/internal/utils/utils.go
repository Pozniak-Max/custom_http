// Package utils provides utility functions for the HTTP server.
package utils

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/request"
	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/response"
)

// JSONResponse represents a JSON response structure.
type JSONResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Message string      `json:"message,omitempty"`
	Time    string      `json:"time"`
}

// WriteJSON writes a JSON response.
func WriteJSON(w *response.Writer, statusCode response.StatusCode, data interface{}, message string) error {
	jsonResp := JSONResponse{
		Success: statusCode >= 200 && statusCode < 300,
		Data:    data,
		Message: message,
		Time:    time.Now().Format(time.RFC3339),
	}

	if !jsonResp.Success {
		jsonResp.Error = message
		jsonResp.Message = ""
	}

	jsonData, err := json.MarshalIndent(jsonResp, "", "  ")
	if err != nil {
		return err
	}

	h := response.GetDefaultHeaders(len(jsonData))
	h.Replace("Content-Type", "application/json")
	w.WriteStatusLine(statusCode)
	w.WriteHeaders(*h)
	w.WriteBody(jsonData)
	return nil
}

// WriteError writes an error JSON response.
func WriteError(w *response.Writer, statusCode response.StatusCode, message string) error {
	return WriteJSON(w, statusCode, nil, message)
}

// WriteSuccess writes a success JSON response.
func WriteSuccess(w *response.Writer, data interface{}, message string) error {
	return WriteJSON(w, response.StatusOk, data, message)
}

// ParseQueryParams parses query parameters from a request.
func ParseQueryParams(req *request.Request) map[string]string {
	params := make(map[string]string)
	
	if req.RequestLine.RequestTarget == "" {
		return params
	}
	
	// Split URL and query string
	parts := strings.Split(req.RequestLine.RequestTarget, "?")
	if len(parts) < 2 {
		return params
	}
	
	query := parts[1]
	values, err := url.ParseQuery(query)
	if err != nil {
		return params
	}
	
	for key, value := range values {
		if len(value) > 0 {
			params[key] = value[0]
		}
	}
	
	return params
}

// GetClientIP extracts the client IP from the request.
func GetClientIP(req *request.Request) string {
	// In a real implementation, you'd check X-Forwarded-For, X-Real-IP headers
	// For now, we'll return a placeholder
	return "127.0.0.1"
}

// ParseInt safely parses a string to an integer with a default value.
func ParseInt(s string, defaultValue int) int {
	if s == "" {
		return defaultValue
	}
	
	value, err := strconv.Atoi(s)
	if err != nil {
		return defaultValue
	}
	
	return value
}

// ParseBool safely parses a string to a boolean with a default value.
func ParseBool(s string, defaultValue bool) bool {
	if s == "" {
		return defaultValue
	}
	
	value, err := strconv.ParseBool(s)
	if err != nil {
		return defaultValue
	}
	
	return value
}

// GetContentType determines the content type based on file extension or content.
func GetContentType(filename string) string {
	ext := strings.ToLower(filename)
	if strings.Contains(ext, ".") {
		ext = ext[strings.LastIndex(ext, "."):]
	}
	
	switch ext {
	case ".html", ".htm":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "application/javascript"
	case ".json":
		return "application/json"
	case ".xml":
		return "application/xml"
	case ".txt":
		return "text/plain"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	case ".svg":
		return "image/svg+xml"
	case ".pdf":
		return "application/pdf"
	case ".zip":
		return "application/zip"
	case ".mp4":
		return "video/mp4"
	case ".mp3":
		return "audio/mpeg"
	default:
		return "application/octet-stream"
	}
}

// FormatBytes formats bytes into human-readable format.
func FormatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

// GetUserAgent extracts the user agent from the request headers.
func GetUserAgent(req *request.Request) string {
	if userAgent, exists := req.Headers.Get("user-agent"); exists {
		return userAgent
	}
	return "Unknown"
}

// ValidateHTTPVersion validates the HTTP version in the request.
func ValidateHTTPVersion(req *request.Request) bool {
	return req.RequestLine.HttpVersion == "1.1"
}
