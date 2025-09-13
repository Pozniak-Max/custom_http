// Package request provides HTTP request parsing functionality.
// It implements a state machine-based parser for HTTP/1.1 requests from raw TCP data.
package request

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/Pozniak-Max/custom_http/httpfromtcp/internal/headers"
)

// RequestLine represents the first line of an HTTP request.
type RequestLine struct {
	HttpVersion   string // HTTP version (e.g., "1.1")
	RequestTarget string // Request target (e.g., "/path")
	Method        string // HTTP method (e.g., "GET", "POST")
}

// Request represents a parsed HTTP request.
type Request struct {
	RequestLine RequestLine
	Headers     *headers.Headers
	state       parserState
	Body        string
}

func getInt(headers *headers.Headers, name string, defaultValue int) int {
	valueStr, exists := headers.Get(strings.ToLower(name))
	if !exists {
		return defaultValue
	}
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	return value
}

func newRequest() *Request {
	return &Request{
		state: StateInit,
		Headers: headers.NewHeaders(),
		Body: "",
	}
}

var errorMalformedRequestLine = fmt.Errorf("malformed request-line")
// var errorUnsupportedHttpVersion = fmt.Errorf("unsupported http version")
var errorRequestInErrorState = fmt.Errorf("request in error state")
var SEPARATOR = []byte("\r\n")

type parserState string
const (
	StateInit parserState = "init"
	StateHeaders parserState = "headers"
	StateBody parserState = "body"
	StateDone parserState = "done"
	StateError parserState = "error"
)

func parseRequestLine (b []byte) (*RequestLine, int, error) {
	idx := bytes.Index(b, SEPARATOR)
	if idx == -1 {
		return nil, 0, nil
	}
	startLine := b[:idx]
	read := idx + len(SEPARATOR)

	parts := bytes.Split(startLine, []byte(" "))
	if len(parts) != 3 {
		return nil, 0, errorMalformedRequestLine
	}

	httpParts := bytes.Split(parts[2], []byte("/"))
	if len(httpParts) != 2 || string(httpParts[0]) != "HTTP" || string(httpParts[1]) != "1.1" {
		return nil, 0, errorMalformedRequestLine
	}

	rl := &RequestLine{
		Method: string(parts[0]),
		RequestTarget: string(parts[1]),
		HttpVersion: string(httpParts[1]),
	}
	return rl, read, nil
}

func (r *Request) parse(data []byte) (int, error) {
	read := 0

	outer:
		for {
			currentData := data[read:]
			
			switch r.state {

			case StateError:
				return 0, errorRequestInErrorState

			case StateInit:
				rl, n, err := parseRequestLine(currentData)
				if err != nil {
					r.state = StateError
					return 0, err
				}
				if n == 0 {
					break outer
				}
				r.RequestLine = *rl
				read += n
				r.state = StateHeaders

			case StateHeaders:
				n, done, err := r.Headers.Parse(currentData)
				if err != nil {
					r.state = StateError
					return 0, err
				}
				if done {
					r.state = StateBody
				}
				if n == 0 {
					break outer
				}
				read += n
			
			case StateBody:
				length := getInt(r.Headers, "content-length", 0)
				if length == 0 {
					r.state = StateDone
					break
				}
				
				remaining := min(length - len((r.Body)), len(currentData))
				r.Body += string(currentData[:remaining])
				read += remaining

				if len(r.Body) == length {
					r.state = StateDone
				}


			case StateDone:
			 	break outer

			default:
				panic("unexpected error")
			}
		}

	return read, nil
}

func (r *Request) done() bool {
	return r.state == StateDone || r.state == StateError
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	request := newRequest()
	buf := make([]byte, 1024)
	bufLen := 0 
	for !request.done() {
		n, err := reader.Read(buf[bufLen:])
		if err != nil {
			
			return nil, err
		}
		bufLen += n
		readN, err := request.parse(buf[:bufLen])
		if err != nil {
			
			return nil, err
		}
		copy(buf, buf[readN:bufLen])
		bufLen -= readN

	}
	
	return request, nil
}