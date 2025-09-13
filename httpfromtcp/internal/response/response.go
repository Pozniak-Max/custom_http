// Package response provides HTTP response generation functionality.
// It includes status codes, header management, and response writing capabilities.
package response

import (
	"fmt"
	"io"

	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/headers"
)

// Response represents an HTTP response (currently unused but reserved for future use).
type Response struct {
}

// StatusCode represents an HTTP status code.
type StatusCode int

const (
	StatusOk                  StatusCode = 200
	StatusBadRequest          StatusCode = 400
	StatusNotFound            StatusCode = 404
	StatusMethodNotAllowed    StatusCode = 405
	StatusInternalServerError StatusCode = 500
	StatusNotImplemented      StatusCode = 501
)


func GetDefaultHeaders(contentLen int) *headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", fmt.Sprintf("%d", contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")

	return h
}

// Writer provides methods for writing HTTP responses to an underlying io.Writer.
type Writer struct {
	writer io.Writer
}

func NewWriter(writer io.Writer) *Writer {
	return &Writer{
		writer: writer,
	}
}
func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	statusLine := []byte{}
	switch statusCode {
	case StatusOk:
		statusLine = []byte("HTTP/1.1 200 OK\r\n")
	case StatusBadRequest:
		statusLine = []byte("HTTP/1.1 400 Bad Request\r\n")
	case StatusNotFound:
		statusLine = []byte("HTTP/1.1 404 Not Found\r\n")
	case StatusMethodNotAllowed:
		statusLine = []byte("HTTP/1.1 405 Method Not Allowed\r\n")
	case StatusInternalServerError:
		statusLine = []byte("HTTP/1.1 500 Internal Server Error\r\n")
	case StatusNotImplemented:
		statusLine = []byte("HTTP/1.1 501 Not Implemented\r\n")
	default:
		return fmt.Errorf("unrecognized status code: %d", statusCode)
	}
	_, err := w.writer.Write(statusLine)
	return err
}
func (w *Writer) WriteHeaders(h headers.Headers) error {
	b := []byte{}
	h.ForEach(func(n, v string) {
		b = fmt.Appendf(b, "%v: %v\r\n", n, v)
	})
	b = fmt.Append(b, "\r\n")
	_, err := w.writer.Write(b)

	return err
}
func (w *Writer) WriteBody(p []byte) (int, error) {
	n, err := w.writer.Write(p)

	return n, err
}