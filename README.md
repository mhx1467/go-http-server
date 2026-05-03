# HTTP Server in Go

A project that builds a simple HTTP/1.1 server directly on top of raw TCP sockets in Go.

Instead of relying on Go's `net/http` server stack, this project parses incoming requests, manages headers, writes responses, and streams chunked bodies manually. The result is a small server that makes the mechanics of HTTP visible in code.

## Why this project matters

This project was built to understand what happens underneath a higher-level web framework:

- accepting TCP connections and handling them sequentially
- parsing HTTP request lines, headers, and bodies from a byte stream
- validating and normalizing header fields
- constructing valid HTTP/1.1 responses by hand
- supporting fixed-length and chunked transfer responses
- adding trailer headers for streamed content
- reading and interpreting RFC standards for web technologies

It is intentionally small, but it touches real protocol-level concerns that most applications delegate to a framework.

## Features

- Custom TCP server with graceful shutdown on `SIGINT` / `SIGTERM`
- Request parser for:
  - request line
  - headers
  - optional body via `Content-Length`
- Case-insensitive header storage and parsing
- Response writer with explicit write states
- HTML responses for different routes and status codes
- Static video response from `assets/vim.mp4`
- Chunked proxy streaming from `httpbin.org`
- Optional trailer headers with streamed SHA-256 checksum and content length
- Unit tests covering request parsing, header parsing, and response writing

## Project structure

```text
.
├── cmd/
│   ├── httpserver/   # main HTTP server entrypoint
│   ├── tcplistener/  # simple TCP request inspection utility
│   └── udpsender/    # small UDP sender experiment
├── internal/
│   ├── headers/      # header parsing and normalization
│   ├── request/      # HTTP request parsing from raw bytes
│   ├── response/     # HTTP response writer and chunked output
│   ├── server/       # TCP listener and connection handling
│   └── shared/       # shared protocol constants
└── assets/
    └── vim.mp4
```

## Endpoints

The main server listens on `localhost:42069`.

- `/`  
  Returns a `200 OK` HTML response.

- `/yourproblem`  
  Returns a `400 Bad Request` HTML response.

- `/myproblem`  
  Returns a `500 Internal Server Error` HTML response.

- `/video`  
  Returns `assets/vim.mp4` with `Content-Type: video/mp4`.

- `/httpbin/<path>`  
  Proxies content from `https://httpbin.org/<path>` and streams it back using chunked transfer encoding.

- `/httpbin/html`  
  Same as above, but also sends trailer headers:
  - `X-Content-Sha256`
  - `X-Content-Length`

## Running the server

### Requirements

- Go `1.26.2` or compatible

### Start

```bash
go run ./cmd/httpserver
```

Server address:

```text
http://localhost:42069
```

## Example requests

```bash
curl -i http://localhost:42069/
curl -i http://localhost:42069/yourproblem
curl -i http://localhost:42069/myproblem
curl -i http://localhost:42069/video
curl -i http://localhost:42069/httpbin/json
curl -i --raw http://localhost:42069/httpbin/html
```

## Running tests

```bash
go test ./...
```

## What I focused on

When building this project, the goal was not feature breadth. The goal was to get close to the protocol and implement the moving parts myself:

- reading from a live stream with a growing buffer
- tracking parser state across request sections
- enforcing response write order
- handling chunked transfer encoding correctly
- surfacing low-level HTTP concepts in clear, testable packages

## Notes

- The server binds to `localhost:42069`.
- Connection handling is currently sequential rather than concurrent.
- The `httpbin` routes depend on external network access to `httpbin.org`.
- This project is best read as an HTTP internals exercise and protocol implementation project, rather than a production web server.
