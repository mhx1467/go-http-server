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
	"strconv"
	"strings"
	"syscall"

	"github.com/mhx1467/httpfromtcp/internal/headers"
	"github.com/mhx1467/httpfromtcp/internal/request"
	"github.com/mhx1467/httpfromtcp/internal/response"
	"github.com/mhx1467/httpfromtcp/internal/server"
)

const port = 42069

func router(w response.Writer, req *request.Request) {
	path := req.RequestLine.RequestTarget

	switch {
	case path == "/video":
		videoHandler(w)

	case path == "/yourproblem":
		htmlStatusHandler(w, response.StatusBadRequest, "Your request honestly kinda sucked.")

	case path == "/myproblem":
		htmlStatusHandler(w, response.StatusInternalServerError, "Okay, you know what? This one is on me.")

	case strings.HasPrefix(path, "/httpbin/html"):
		proxyHTTPBinHandler(w, req, true)

	case strings.HasPrefix(path, "/httpbin/"):
		proxyHTTPBinHandler(w, req, false)

	default:
		htmlStatusHandler(w, response.StatusOK, "Your request was an absolute banger.")
	}
}

func videoHandler(w response.Writer) {
	video, err := os.ReadFile("assets/vim.mp4")
	if err != nil {
		log.Println("read video:", err)
		htmlStatusHandler(w, response.StatusInternalServerError, "Failed to read video file.")
		return
	}

	respHeaders := response.GetDefaultHeaders(len(video))
	respHeaders.Set("Content-Type", "video/mp4")
	respHeaders.Set("Accept-Ranges", "bytes")

	if err := w.WriteStatusLine(response.StatusOK); err != nil {
		log.Println("write status line:", err)
		return
	}

	if err := w.WriteHeaders(respHeaders); err != nil {
		log.Println("write headers:", err)
		return
	}

	if _, err := w.WriteBody(video); err != nil {
		log.Println("write video body:", err)
		return
	}
}

func htmlStatusHandler(w response.Writer, statusCode response.StatusCode, bodyMessage string) {
	statusMessage := response.StatusCodeToMessageMap[statusCode]

	body := fmt.Sprintf(`<!DOCTYPE html>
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

	writeHTML(w, statusCode, body)
}

func writeHTML(w response.Writer, statusCode response.StatusCode, body string) {
	respHeaders := response.GetDefaultHeaders(len(body))
	respHeaders.Set("Content-Type", "text/html")

	if err := w.WriteStatusLine(statusCode); err != nil {
		log.Println("write status line:", err)
		return
	}

	if err := w.WriteHeaders(respHeaders); err != nil {
		log.Println("write headers:", err)
		return
	}

	if _, err := w.WriteBody([]byte(body)); err != nil {
		log.Println("write body:", err)
		return
	}
}

func proxyHTTPBinHandler(w response.Writer, req *request.Request, withTrailers bool) {
	rawPath := strings.TrimPrefix(req.RequestLine.RequestTarget, "/httpbin/")
	upstreamURL := fmt.Sprintf("https://httpbin.org/%s", rawPath)

	resp, err := http.Get(upstreamURL)
	if err != nil {
		log.Println("upstream request:", err)
		htmlStatusHandler(w, response.StatusInternalServerError, "Failed to reach upstream server.")
		return
	}
	defer resp.Body.Close()

	respHeaders := response.GetDefaultHeaders(0)
	respHeaders.Delete("Content-Length")
	respHeaders.Set("Transfer-Encoding", "chunked")

	if withTrailers {
		respHeaders.Set("Trailer", "X-Content-Sha256, X-Content-Length")
	}

	if err := w.WriteStatusLine(response.StatusOK); err != nil {
		log.Println("write status line:", err)
		return
	}

	if err := w.WriteHeaders(respHeaders); err != nil {
		log.Println("write headers:", err)
		return
	}

	if err := streamChunkedBody(w, resp.Body, withTrailers); err != nil {
		log.Println("stream chunked body:", err)
	}
}

func streamChunkedBody(w response.Writer, r io.Reader, withTrailers bool) error {
	buf := make([]byte, 1024)

	h := sha256.New()
	totalBytes := 0

	for {
		n, readErr := r.Read(buf)

		if n > 0 {
			chunk := buf[:n]

			if withTrailers {
				totalBytes += n
				if _, err := h.Write(chunk); err != nil {
					return err
				}
			}

			if _, err := w.WriteChunkedBody(chunk); err != nil {
				return err
			}
		}

		if readErr != nil {
			if readErr != io.EOF {
				return readErr
			}

			if _, err := w.WriteChunkedBodyDone(nil); err != nil {
				return err
			}

			if withTrailers {
				trailerHeaders := headers.NewHeaders()
				trailerHeaders.Set("X-Content-Sha256", hex.EncodeToString(h.Sum(nil)))
				trailerHeaders.Set("X-Content-Length", strconv.Itoa(totalBytes))

				if err := w.WriteTrailer(trailerHeaders); err != nil {
					return err
				}
			}

			return nil
		}
	}
}

func main() {
	srv, err := server.Serve(port, router)
	if err != nil {
		log.Fatalf("Error when starting server: %v", err)
	}
	defer srv.Close()

	log.Println("Server started on port:", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	log.Println("Server gracefully stopped")
}
