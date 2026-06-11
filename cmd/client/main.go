package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Uso: %s <path> [header: valor...]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Ej:  %s /hello.txt\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Ej:  %s /test.txt User-Agent: duhtp-cliente\n", os.Args[0])
		os.Exit(1)
	}

	conn, err := net.Dial("tcp", "localhost:6767")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error conectando al servidor: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	var req strings.Builder
	req.WriteString("DUHTP 1.0\r\n")
	req.WriteString(fmt.Sprintf("GET %s\r\n", os.Args[1]))
	for _, arg := range os.Args[2:] {
		req.WriteString(arg + "\r\n")
	}
	req.WriteString("\r\n")

	fmt.Printf(">>> Enviando request:\n%s", req.String())
	conn.Write([]byte(req.String()))

	r := bufio.NewReader(conn)

	statusLine, err := r.ReadString('\n')
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error leyendo status: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("<<< %s", strings.TrimRight(statusLine, "\r\n"))

	contentLen := 0
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "\nError leyendo header: %v\n", err)
			os.Exit(1)
		}
		line = strings.TrimRight(line, "\r\n")
		if line == "" {
			break
		}
		fmt.Printf("\n<<< %s", line)
		if strings.HasPrefix(line, "Content-Length:") {
			contentLen, _ = strconv.Atoi(strings.TrimSpace(line[15:]))
		}
	}

	fmt.Println()

	if contentLen > 0 {
		body := make([]byte, contentLen)
		_, err := io.ReadFull(r, body)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error leyendo body: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("<<< Body: %s\n", string(body))
	}
}
