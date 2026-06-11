package main

import (
	"bufio"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// parseRequest tests
// ---------------------------------------------------------------------------

func TestParseRequest_Valid(t *testing.T) {
	raw := "DUHTP 1.0\r\nGET /hola\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	req, err := parseRequest(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Method != "GET" {
		t.Fatalf("expected GET, got %q", req.Method)
	}
	if req.Path != "/hola" {
		t.Fatalf("expected /hola, got %q", req.Path)
	}
	if len(req.Headers) != 0 {
		t.Fatalf("expected 0 headers, got %d", len(req.Headers))
	}
}

func TestParseRequest_WithHeaders(t *testing.T) {
	raw := "DUHTP 1.0\r\nGET /test\r\nUser-Agent: go\r\nAccept: */*\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	req, err := parseRequest(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Method != "GET" {
		t.Fatalf("expected GET, got %q", req.Method)
	}
	if req.Path != "/test" {
		t.Fatalf("expected /test, got %q", req.Path)
	}
	if len(req.Headers) != 2 {
		t.Fatalf("expected 2 headers, got %d", len(req.Headers))
	}
	if req.Headers["User-Agent"] != "go" {
		t.Fatalf("expected User-Agent 'go', got %q", req.Headers["User-Agent"])
	}
	if req.Headers["Accept"] != "*/*" {
		t.Fatalf("expected Accept '*/*', got %q", req.Headers["Accept"])
	}
}

func TestParseRequest_InvalidProtocol(t *testing.T) {
	raw := "HTTP 1.1\r\nGET /x\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	_, err := parseRequest(r)
	if err == nil {
		t.Fatal("expected error for invalid protocol")
	}
	if !strings.Contains(err.Error(), "invalid protocol line") {
		t.Fatalf("expected 'invalid protocol line' error, got: %v", err)
	}
}

func TestParseRequest_Empty(t *testing.T) {
	r := bufio.NewReader(strings.NewReader(""))
	_, err := parseRequest(r)
	if err == nil {
		t.Fatal("expected error for empty input")
	}
}

func TestParseRequest_MissingRequestLine(t *testing.T) {
	raw := "DUHTP 1.0\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	_, err := parseRequest(r)
	if err == nil {
		t.Fatal("expected error for missing request line")
	}
	if !strings.Contains(err.Error(), "invalid request line") {
		t.Fatalf("expected 'invalid request line' error, got: %v", err)
	}
}

func TestParseRequest_MalformedRequestLine(t *testing.T) {
	raw := "DUHTP 1.0\r\nINVALID\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	_, err := parseRequest(r)
	if err == nil {
		t.Fatal("expected error for malformed request line")
	}
}

func TestParseRequest_EmptyMethod(t *testing.T) {
	raw := "DUHTP 1.0\r\n /path\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	_, err := parseRequest(r)
	if err == nil {
		t.Fatal("expected error for empty method")
	}
}

func TestParseRequest_EmptyPath(t *testing.T) {
	raw := "DUHTP 1.0\r\nGET \r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	_, err := parseRequest(r)
	if err == nil {
		t.Fatal("expected error for empty path")
	}
}

func TestParseRequest_MalformedHeader(t *testing.T) {
	raw := "DUHTP 1.0\r\nGET /x\r\nBadHeaderNoColon\r\nKey: Value\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	req, err := parseRequest(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(req.Headers) != 1 {
		t.Fatalf("expected 1 header (malformed skipped), got %d", len(req.Headers))
	}
	if req.Headers["Key"] != "Value" {
		t.Fatalf("expected Key=Value, got %q", req.Headers["Key"])
	}
}

func TestParseRequest_ExtraSpacesInHeader(t *testing.T) {
	raw := "DUHTP 1.0\r\nGET /x\r\n  Content-Type  :  text/plain  \r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	req, err := parseRequest(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Headers["Content-Type"] != "text/plain" {
		t.Fatalf("expected Content-Type 'text/plain', got %q", req.Headers["Content-Type"])
	}
}

func TestParseRequest_MultipleColonsInValue(t *testing.T) {
	raw := "DUHTP 1.0\r\nGET /x\r\nTime: 12:30:00\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	req, err := parseRequest(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Headers["Time"] != "12:30:00" {
		t.Fatalf("expected Time '12:30:00', got %q", req.Headers["Time"])
	}
}

func TestParseRequest_OnlyProtocolThenClose(t *testing.T) {
	raw := "DUHTP 1.0\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	_, err := parseRequest(r)
	if err == nil {
		t.Fatal("expected error for incomplete request")
	}
}

func TestParseRequest_MethodWithSpaces(t *testing.T) {
	raw := "DUHTP 1.0\r\nPOST /submit\r\n\r\n"
	r := bufio.NewReader(strings.NewReader(raw))
	req, err := parseRequest(r)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Method != "POST" {
		t.Fatalf("expected POST, got %q", req.Method)
	}
	if req.Path != "/submit" {
		t.Fatalf("expected /submit, got %q", req.Path)
	}
}

// ---------------------------------------------------------------------------
// formatResponse tests
// ---------------------------------------------------------------------------

func TestFormatResponse_200(t *testing.T) {
	resp := &Response{
		StatusCode: 200,
		StatusText: "OK",
		Headers:    map[string]string{"Content-Type": "text/plain"},
		Body:       []byte("OK"),
	}
	data := string(formatResponse(resp))

	if !strings.Contains(data, "DUHTP 1.0 200 OK\r\n") {
		t.Fatalf("missing status line in:\n%s", data)
	}
	if !strings.Contains(data, "Content-Type: text/plain\r\n") {
		t.Fatalf("missing Content-Type header in:\n%s", data)
	}
	if !strings.Contains(data, "Content-Length: 2\r\n") {
		t.Fatalf("missing/wrong Content-Length in:\n%s", data)
	}
	if !strings.Contains(data, "\r\n\r\nOK") {
		t.Fatalf("missing body after headers in:\n%s", data)
	}
}

func TestFormatResponse_404(t *testing.T) {
	resp := &Response{
		StatusCode: 404,
		StatusText: "Not Found",
		Headers:    map[string]string{"Content-Type": "text/plain"},
		Body:       []byte("Not Found: /missing"),
	}
	data := string(formatResponse(resp))

	if !strings.Contains(data, "DUHTP 1.0 404 Not Found\r\n") {
		t.Fatalf("missing status line in:\n%s", data)
	}
	if !strings.Contains(data, "Content-Length: 19\r\n") {
		t.Fatalf("missing/wrong Content-Length in:\n%s", data)
	}
}

func TestFormatResponse_EmptyBody(t *testing.T) {
	resp := &Response{
		StatusCode: 204,
		StatusText: "No Content",
		Headers:    map[string]string{},
		Body:       []byte{},
	}
	data := string(formatResponse(resp))

	if !strings.Contains(data, "DUHTP 1.0 204 No Content\r\n") {
		t.Fatalf("missing status line in:\n%s", data)
	}
	if !strings.Contains(data, "Content-Length: 0\r\n") {
		t.Fatalf("expected Content-Length 0 in:\n%s", data)
	}
}

func TestFormatResponse_CustomHeaders(t *testing.T) {
	resp := &Response{
		StatusCode: 200,
		StatusText: "OK",
		Headers: map[string]string{
			"Content-Type": "text/plain",
			"X-Custom":     "myvalue",
		},
		Body: []byte("data"),
	}
	data := string(formatResponse(resp))

	if !strings.Contains(data, "X-Custom: myvalue\r\n") {
		t.Fatalf("missing custom header in:\n%s", data)
	}
}

func TestFormatResponse_NilBody(t *testing.T) {
	resp := &Response{
		StatusCode: 200,
		StatusText: "OK",
		Headers:    map[string]string{},
		Body:       nil,
	}
	data := string(formatResponse(resp))

	if !strings.Contains(data, "Content-Length: 0\r\n") {
		t.Fatalf("expected Content-Length 0 for nil body in:\n%s", data)
	}
}

// ---------------------------------------------------------------------------
// resolvePath tests
// ---------------------------------------------------------------------------

func TestResolvePath_Normal(t *testing.T) {
	got, err := resolvePath("/hello.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("www", "hello.txt")
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestResolvePath_Root(t *testing.T) {
	got, err := resolvePath("/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("www", "index.txt")
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestResolvePath_Subdirectory(t *testing.T) {
	got, err := resolvePath("/subdir/file.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("www", "subdir", "file.txt")
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestResolvePath_DotSlash(t *testing.T) {
	got, err := resolvePath("/./foo.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("www", "foo.txt")
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

func TestResolvePath_PathTraversal(t *testing.T) {
	_, err := resolvePath("/../../../etc/passwd")
	if err != nil {
		// This may or may not error depending on the implementation.
		// The important thing is the result stays within www.
		return
	}
	got, _ := resolvePath("/../../../etc/passwd")
	want := filepath.Join("www", "etc", "passwd")
	if got != want {
		t.Fatalf("expected %q (within www), got %q", want, got)
	}
}

func TestResolvePath_NoLeadingSlash(t *testing.T) {
	got, err := resolvePath("foo.txt")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join("www", "foo.txt")
	if got != want {
		t.Fatalf("expected %q, got %q", want, got)
	}
}

// ---------------------------------------------------------------------------
// contentType tests
// ---------------------------------------------------------------------------

func TestContentType_Text(t *testing.T) {
	if ct := contentType("file.txt"); ct != "text/plain" {
		t.Fatalf("expected text/plain, got %q", ct)
	}
}

func TestContentType_Html(t *testing.T) {
	if ct := contentType("file.html"); ct != "text/html" {
		t.Fatalf("expected text/html, got %q", ct)
	}
}

func TestContentType_Unknown(t *testing.T) {
	if ct := contentType("file.xyz"); ct != "text/plain" {
		t.Fatalf("expected text/plain (default), got %q", ct)
	}
}

func TestContentType_NoExt(t *testing.T) {
	if ct := contentType("README"); ct != "text/plain" {
		t.Fatalf("expected text/plain (default), got %q", ct)
	}
}

// ---------------------------------------------------------------------------
// handleConnection integration tests
// ---------------------------------------------------------------------------

func setupTestEnv(t *testing.T) (wwwDir string, cleanup func()) {
	tmpDir := t.TempDir()
	wwwPath := filepath.Join(tmpDir, "www")
	if err := os.MkdirAll(wwwPath, 0755); err != nil {
		t.Fatalf("failed to create www dir: %v", err)
	}

	oldDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to getwd: %v", err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir: %v", err)
	}

	oldWwwDir := wwwDir
	wwwDir = "www"

	cleanup = func() {
		os.Chdir(oldDir)
		wwwDir = oldWwwDir
	}
	return wwwPath, cleanup
}

func TestHandleConnection_FileExists(t *testing.T) {
	wwwPath, cleanup := setupTestEnv(t)
	defer cleanup()

	if err := os.WriteFile(filepath.Join(wwwPath, "test.txt"), []byte("hello world"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	client, server := net.Pipe()
	defer client.Close()

	go handleConnection(server)

	client.Write([]byte("DUHTP 1.0\r\nGET /test.txt\r\n\r\n"))

	resp, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	respStr := string(resp)

	if !strings.Contains(respStr, "DUHTP 1.0 200 OK\r\n") {
		t.Fatalf("expected 200 OK in response:\n%s", respStr)
	}
	if !strings.Contains(respStr, "Content-Type: text/plain\r\n") {
		t.Fatalf("expected Content-Type header in:\n%s", respStr)
	}
	if !strings.Contains(respStr, "Content-Length: 11\r\n") {
		t.Fatalf("expected Content-Length 11 in:\n%s", respStr)
	}
	if !strings.Contains(respStr, "\r\n\r\nhello world") {
		t.Fatalf("expected body 'hello world' in:\n%s", respStr)
	}
}

func TestHandleConnection_Root(t *testing.T) {
	wwwPath, cleanup := setupTestEnv(t)
	defer cleanup()

	if err := os.WriteFile(filepath.Join(wwwPath, "index.txt"), []byte("INDEX"), 0644); err != nil {
		t.Fatalf("failed to write index.txt: %v", err)
	}

	client, server := net.Pipe()
	defer client.Close()

	go handleConnection(server)

	client.Write([]byte("DUHTP 1.0\r\nGET /\r\n\r\n"))

	resp, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	respStr := string(resp)

	if !strings.Contains(respStr, "DUHTP 1.0 200 OK\r\n") {
		t.Fatalf("expected 200 OK in:\n%s", respStr)
	}
	if !strings.Contains(respStr, "\r\n\r\nINDEX") {
		t.Fatalf("expected 'INDEX' body in:\n%s", respStr)
	}
}

func TestHandleConnection_FileNotFound(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	client, server := net.Pipe()
	defer client.Close()

	go handleConnection(server)

	client.Write([]byte("DUHTP 1.0\r\nGET /noexiste.txt\r\n\r\n"))

	resp, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	respStr := string(resp)

	if !strings.Contains(respStr, "DUHTP 1.0 404 Not Found\r\n") {
		t.Fatalf("expected 404 Not Found in:\n%s", respStr)
	}
	if !strings.Contains(respStr, "Not Found: /noexiste.txt") {
		t.Fatalf("expected 'Not Found: /noexiste.txt' in:\n%s", respStr)
	}
}

func TestHandleConnection_InvalidRequest(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	client, server := net.Pipe()
	defer client.Close()

	go handleConnection(server)

	client.Write([]byte("INVALID\r\n\r\n"))

	resp, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	respStr := string(resp)

	if !strings.Contains(respStr, "DUHTP 1.0 400 Bad Request\r\n") {
		t.Fatalf("expected 400 Bad Request in:\n%s", respStr)
	}
}

func TestHandleConnection_WrongMethod(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	client, server := net.Pipe()
	defer client.Close()

	go handleConnection(server)

	client.Write([]byte("DUHTP 1.0\r\nPOST /test\r\n\r\n"))

	resp, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	respStr := string(resp)

	if !strings.Contains(respStr, "DUHTP 1.0 405 Method Not Allowed\r\n") {
		t.Fatalf("expected 405 Method Not Allowed in:\n%s", respStr)
	}
}

func TestHandleConnection_SubdirectoryFile(t *testing.T) {
	wwwPath, cleanup := setupTestEnv(t)
	defer cleanup()

	subDir := filepath.Join(wwwPath, "sub")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("failed to create sub dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "data.txt"), []byte("sub data"), 0644); err != nil {
		t.Fatalf("failed to write data.txt: %v", err)
	}

	client, server := net.Pipe()
	defer client.Close()

	go handleConnection(server)

	client.Write([]byte("DUHTP 1.0\r\nGET /sub/data.txt\r\n\r\n"))

	resp, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	respStr := string(resp)

	if !strings.Contains(respStr, "DUHTP 1.0 200 OK\r\n") {
		t.Fatalf("expected 200 OK in:\n%s", respStr)
	}
	if !strings.Contains(respStr, "\r\n\r\nsub data") {
		t.Fatalf("expected body 'sub data' in:\n%s", respStr)
	}
}

func TestHandleConnection_WithHeaders(t *testing.T) {
	wwwPath, cleanup := setupTestEnv(t)
	defer cleanup()

	if err := os.WriteFile(filepath.Join(wwwPath, "data.txt"), []byte("headers test"), 0644); err != nil {
		t.Fatalf("failed to write data.txt: %v", err)
	}

	client, server := net.Pipe()
	defer client.Close()

	go handleConnection(server)

	request := "DUHTP 1.0\r\nGET /data.txt\r\nUser-Agent: test\r\nAccept: text/plain\r\n\r\n"
	client.Write([]byte(request))

	resp, err := io.ReadAll(client)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	respStr := string(resp)

	if !strings.Contains(respStr, "DUHTP 1.0 200 OK\r\n") {
		t.Fatalf("expected 200 OK in:\n%s", respStr)
	}
	if !strings.Contains(respStr, "\r\n\r\nheaders test") {
		t.Fatalf("expected body 'headers test' in:\n%s", respStr)
	}
}
