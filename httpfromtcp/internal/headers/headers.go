// Package headers provides HTTP header parsing and manipulation functionality.
// It implements RFC 7230 compliant header field parsing and storage.
package headers

import (
	"bytes"
	"fmt"
	"strings"
)

func isToken (str []byte) bool {
	for _, ch := range str {
		switch  {
		case 'A' <= ch && ch <= 'Z':
			continue
		case 'a' <= ch && ch <= 'z':
			continue
		case '0' <= ch && ch <= '9':
			continue
			case ch == '!' || ch == '#' || ch == '$' || ch == '%' ||
			ch == '&' || ch == '\'' || ch == '*' || ch == '+' ||
			ch == '-' || ch == '.' || ch == '^' || ch == '_' ||
			ch == '`' || ch == '|' || ch == '~':
			continue
		default:
			return false
		}
	}
	return true
}

var separator = []byte("\r\n")

func parseHeader(fieldLine []byte) (string, string, error) {
	parts := bytes.SplitN(fieldLine, []byte(":"), 2)
	if len(parts) != 2 {
		return  "", "", fmt.Errorf("malformed field line")
	}
	name := parts[0]
	value := bytes.TrimSpace(parts[1])

	if bytes.HasSuffix(name, []byte(" ")){
		return  "", "", fmt.Errorf("malformed field name")
	}

	return string(name), string(value), nil
}

// Headers represents a collection of HTTP headers.
// Headers are stored in lowercase for case-insensitive access.
type Headers struct {
	headers map[string]string
}

func NewHeaders() *Headers {
	return &Headers{
		headers: map[string]string{},
	}
}

func (h *Headers) Get(name string) (string, bool) {
	str, ok := h.headers[strings.ToLower(name)]
	return str, ok
}

func (h *Headers) Set(name, value string) {
	name = strings.ToLower(name)
	if val, ok := h.headers[name]; ok {
		h.headers[name] = fmt.Sprintf("%s,%s", val, value)
	}else {
		h.headers[name] = value
	}
}

func (h *Headers) Replace(name, value string) {
	name = strings.ToLower(name)
	h.headers[name] = value
}

func (h *Headers) Delete(name string) {
	name = strings.ToLower(name)
	delete(h.headers, name)
}

func (h *Headers) ForEach(cb func(n, v string)) {
	for n, v := range h.headers{
		cb(n, v)
	}
}

func (h *Headers) Parse(data []byte) (int, bool, error) {
	read := 0
	done := false
	for {
		idx := bytes.Index(data[read:], separator)

		if idx == -1 {
			break
		}

		// Empty Header
		if idx == 0 {
			done = true
			read += len(separator)
			break
		}

		name, value, err := parseHeader(data[read:read+idx])
		if err != nil {
			return 0, false, err
		}
		if !isToken([]byte(name)) {
			return 0, false, fmt.Errorf("malformed header name")
		}
		read += idx + len(separator)
		h.Set(name, value)

	}
	return read, done, nil
}