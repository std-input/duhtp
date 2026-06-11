package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
)

type Request struct {
	Method  string
	Path    string
	Headers map[string]string
}

type Response struct {
	StatusCode int
	StatusText string
	Headers    map[string]string
	Body       []byte
}

var statusTexts = map[int]string{
	200: "OK",
	400: "Bad Request",
	404: "Not Found",
	405: "Method Not Allowed",
	500: "Internal Server Error",
}

var wwwDir = "www"

func parseRequest(r *bufio.Reader) (*Request, error) {
	protoLine, err := r.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read protocol line: %w", err)
	}
	protoLine = strings.TrimRight(protoLine, "\r\n")
	if protoLine != "DUHTP 1.0" {
		return nil, fmt.Errorf("invalid protocol line: %q", protoLine)
	}

	reqLine, err := r.ReadString('\n')
	if err != nil {
		return nil, fmt.Errorf("failed to read request line: %w", err)
	}
	reqLine = strings.TrimRight(reqLine, "\r\n")

	parts := strings.SplitN(reqLine, " ", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid request line: %q", reqLine)
	}
	if parts[0] == "" || parts[1] == "" {
		return nil, fmt.Errorf("invalid request line: %q", reqLine)
	}

	req := &Request{
		Method:  parts[0],
		Path:    parts[1],
		Headers: make(map[string]string),
	}

	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return nil, fmt.Errorf("failed to read header: %w", err)
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		colonIdx := strings.Index(line, ":")
		if colonIdx == -1 {
			continue
		}
		key := strings.TrimSpace(line[:colonIdx])
		value := strings.TrimSpace(line[colonIdx+1:])
		if key != "" {
			req.Headers[key] = value
		}
	}

	return req, nil
}

func formatResponse(resp *Response) []byte {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("DUHTP 1.0 %d %s\r\n", resp.StatusCode, resp.StatusText))
	for k, v := range resp.Headers {
		b.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}
	b.WriteString(fmt.Sprintf("Content-Length: %d\r\n", len(resp.Body)))
	b.WriteString("\r\n")
	b.Write(resp.Body)
	return []byte(b.String())
}

func sendResponse(conn net.Conn, resp *Response) {
	data := formatResponse(resp)
	conn.Write(data)
}

func resolvePath(path string) (string, error) {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	clean := filepath.Clean(path)
	if !strings.HasPrefix(clean, "/") {
		return "", fmt.Errorf("path traversal denied")
	}

	if clean == "/" {
		return filepath.Join(wwwDir, "index.txt"), nil
	}

	relativePath := strings.TrimPrefix(clean, "/")
	resolved := filepath.Join(wwwDir, relativePath)

	absWww, err := filepath.Abs(wwwDir)
	if err != nil {
		return "", err
	}
	absResolved, err := filepath.Abs(resolved)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(absResolved, absWww) {
		return "", fmt.Errorf("path traversal denied")
	}

	return resolved, nil
}

func contentType(filePath string) string {
	ext := filepath.Ext(filePath)
	switch ext {
	case ".txt":
		return "text/plain"
	case ".html", ".htm":
		return "text/html"
	case ".css":
		return "text/css"
	case ".js":
		return "text/javascript"
	case ".json":
		return "application/json"
	case ".png":
		return "image/png"
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".gif":
		return "image/gif"
	default:
		return "text/plain"
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	r := bufio.NewReader(conn)
	req, err := parseRequest(r)
	if err != nil {
		sendResponse(conn, &Response{
			StatusCode: 400,
			StatusText: statusTexts[400],
			Headers:    map[string]string{"Content-Type": "text/plain"},
			Body:       []byte(fmt.Sprintf("Bad Request: %s", err.Error())),
		})
		return
	}

	if req.Method != "GET" {
		sendResponse(conn, &Response{
			StatusCode: 405,
			StatusText: statusTexts[405],
			Headers:    map[string]string{"Content-Type": "text/plain"},
			Body:       []byte(fmt.Sprintf("Method Not Allowed: %s", req.Method)),
		})
		return
	}

	filePath, err := resolvePath(req.Path)
	if err != nil {
		sendResponse(conn, &Response{
			StatusCode: 400,
			StatusText: statusTexts[400],
			Headers:    map[string]string{"Content-Type": "text/plain"},
			Body:       []byte(fmt.Sprintf("Bad Request: %s", err.Error())),
		})
		return
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		if os.IsNotExist(err) {
			sendResponse(conn, &Response{
				StatusCode: 404,
				StatusText: statusTexts[404],
				Headers:    map[string]string{"Content-Type": "text/plain"},
				Body:       []byte(fmt.Sprintf("Not Found: %s", req.Path)),
			})
		} else {
			sendResponse(conn, &Response{
				StatusCode: 500,
				StatusText: statusTexts[500],
				Headers:    map[string]string{"Content-Type": "text/plain"},
				Body:       []byte("Internal Server Error"),
			})
		}
		return
	}

	sendResponse(conn, &Response{
		StatusCode: 200,
		StatusText: statusTexts[200],
		Headers: map[string]string{
			"Content-Type": contentType(filePath),
		},
		Body: data,
	})
}

func main() {
	listener, err := net.Listen("tcp", ":6767")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error starting server: %v\n", err)
		os.Exit(1)
	}
	defer listener.Close()
	fmt.Println("DUHTP server listening on :6767")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error accepting connection: %v\n", err)
			continue
		}
		go handleConnection(conn)
	}
}
