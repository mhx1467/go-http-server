package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/mhx1467/httpfromtcp/internal/headers"
	"github.com/mhx1467/httpfromtcp/internal/request"
	"github.com/mhx1467/httpfromtcp/internal/response"
	"github.com/mhx1467/httpfromtcp/internal/server"
)

const port = 42069

func htmlDemoHandler(w response.Writer, req *request.Request) {
	var (
		statusCode  response.StatusCode
		bodyMessage string
	)

	switch req.RequestLine.RequestTarget {
	case "/yourproblem":
		statusCode = response.StatusBadRequest
		bodyMessage = "Your request honestly kinda sucked."
	case "/myproblem":
		statusCode = response.StatusInternalServerError
		bodyMessage = "Okay, you know what? This one is on me."
	default:
		statusCode = response.StatusOK
		bodyMessage = "Your request was an absolute banger."
	}

	statusMessage := response.StatusCodeToMessageMap[statusCode]

	htmlContent := fmt.Sprintf(`<!DOCTYPE html>
<html>
  <head>
    <title>%d %s</title>
  </head>
  <body>
    <h1>%s</h1>
    <p>%s</p>
  </body>
</html>`,
		statusCode,
		statusMessage,
		statusMessage,
		bodyMessage,
	)

	if err := w.WriteStatusLine(statusCode); err != nil {
		log.Println("write status line:", err)
		return
	}

	headers := response.GetDefaultHeaders(len(htmlContent))
	headers.Set("Content-Type", "text/html")

	if err := w.WriteHeaders(headers); err != nil {
		log.Println("write headers:", err)
		return
	}

	if _, err := w.WriteBody([]byte(htmlContent)); err != nil {
		log.Println("write body:", err)
		return
	}
}

func simpleProxyDemoHandler(w response.Writer, req *request.Request) {
	rawPath := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
	resp, err := http.Get(fmt.Sprintf("https://httpbin.org/%s", rawPath))
	if err != nil {
		return
	}
	defer resp.Body.Close()

	headers := response.GetDefaultHeaders(0) // placeholder 0, as we will override it below
	headers.Delete("Content-Length")
	headers.Set("Transfer-Encoding", "chunked")

	w.WriteStatusLine(response.StatusOK)
	w.WriteHeaders(headers)

	b := make([]byte, 1024)
	for {
		n, err := resp.Body.Read(b)

		if n > 0 {
			if _, werr := w.WriteChunkedBody(b[:n]); werr != nil {
				return
			}
		}

		if err != nil {
			if err == io.EOF {
				if _, werr := w.WriteChunkedBodyDone(nil); werr != nil {
					return
				}
			}
			return
		}
	}
}

func proxyHandlerWithTrailers(w response.Writer, req *request.Request) {
	rawPath := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
	resp, err := http.Get(fmt.Sprintf("https://httpbin.org/%s", rawPath))
	if err != nil {
		return
	}
	defer resp.Body.Close()

	respHeaders := response.GetDefaultHeaders(0) // placeholder 0, as we will override it below
	respHeaders.Delete("Content-Length")
	respHeaders.Set("Transfer-Encoding", "chunked")
	respHeaders.Set("Trailer", "X-Content-Sha256, X-Content-Length")

	w.WriteStatusLine(response.StatusOK)
	w.WriteHeaders(respHeaders)

	b := make([]byte, 1024)
	h := sha256.New()
	totalBytes := 0
	for {
		n, err := resp.Body.Read(b)

		if n > 0 {
			totalBytes += n
			chunk := b[:n]

			if _, err = h.Write(chunk); err != nil {
				return
			}

			if _, werr := w.WriteChunkedBody(b[:n]); werr != nil {
				return
			}
		}

		if err != nil {
			if err == io.EOF {
				if _, werr := w.WriteChunkedBodyDone(nil); werr != nil {
					return
				}

				checksum := hex.EncodeToString(h.Sum(nil))
				trailerHeaders := headers.NewHeaders()
				trailerHeaders["X-Content-Sha256"] = checksum
				trailerHeaders["X-Content-Length"] = fmt.Sprint(totalBytes)

				w.WriteTrailer(trailerHeaders)
			}
			return
		}
	}
}

func demoHandler(w response.Writer, req *request.Request) {
	if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/html") {
		proxyHandlerWithTrailers(w, req)
		return
	}

	if strings.HasPrefix(req.RequestLine.RequestTarget, "/httpbin/") {
		simpleProxyDemoHandler(w, req)
		return
	}

	htmlDemoHandler(w, req)
}

func main() {
	server, err := server.Serve(port, demoHandler)
	if err != nil {
		log.Fatalf("Error when starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port:", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Server gracefully stopped")
}
