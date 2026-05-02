package response

import (
	"bytes"
	"testing"

	"github.com/mhx1467/httpfromtcp/internal/headers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriterWriteStatusLine(t *testing.T) {
	t.Run("Should write status line that includes HTTP tag with version", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(StatusOK)

		require.NoError(t, err)
		assert.Contains(t, buf.String(), "HTTP/1.1")
	})

	t.Run("Should write status line that includes correct status code", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(StatusBadRequest)

		require.NoError(t, err)
		assert.Contains(t, buf.String(), "HTTP/1.1 400")
	})

	t.Run("Status line has empty message in case of status code without mapping", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(1000)

		require.NoError(t, err)
		assert.Equal(t, "HTTP/1.1 1000 \r\n", buf.String())
	})

	t.Run("Should return error when writing status line in invalid state", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(StatusOK)
		require.NoError(t, err)

		err = w.WriteStatusLine(StatusOK)

		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid writer state")
	})
}

func TestWriterWriteHeaders(t *testing.T) {
	t.Run("Should write header in format <field-name>:<WS><field-value>", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(StatusOK)
		require.NoError(t, err)

		testHeaders := headers.NewHeaders()
		testHeaders.Set("Content-Type", "application/json")

		err = w.WriteHeaders(testHeaders)

		require.NoError(t, err)
		assert.Equal(t, "HTTP/1.1 200 OK\r\ncontent-type: application/json\r\n\r\n", buf.String())
	})

	t.Run("Should write multiple headers in format <field-name>:<WS><field-value>", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(StatusOK)
		require.NoError(t, err)

		testHeaders := headers.NewHeaders()
		testHeaders.Set("Content-Type", "application/json")
		testHeaders.Set("X-Powered-By", "Nerd Range")

		err = w.WriteHeaders(testHeaders)

		require.NoError(t, err)
		assert.Contains(t, buf.String(), "content-type: application/json\r\n")
		assert.Contains(t, buf.String(), "x-powered-by: Nerd Range\r\n")
		assert.True(t, bytes.HasSuffix(buf.Bytes(), []byte("\r\n\r\n")))
	})

	t.Run("Should write only single CRLF for empty headers", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(StatusOK)
		require.NoError(t, err)

		testHeaders := headers.NewHeaders()

		err = w.WriteHeaders(testHeaders)

		require.NoError(t, err)
		assert.Equal(t, "HTTP/1.1 200 OK\r\n\r\n", buf.String())
	})

	t.Run("Should return error when writing headers before status line", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteHeaders(headers.NewHeaders())

		require.Error(t, err)
		assert.Contains(t, err.Error(), "invalid writer state")
	})
}

func TestWriterWriteBody(t *testing.T) {
	t.Run("Should write body after status line and headers", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(StatusOK)
		require.NoError(t, err)

		err = w.WriteHeaders(headers.NewHeaders())
		require.NoError(t, err)

		n, err := w.WriteBody([]byte("Hello World!"))

		require.NoError(t, err)
		assert.Equal(t, 12, n)
		assert.Equal(t, "HTTP/1.1 200 OK\r\n\r\nHello World!", buf.String())
	})

	t.Run("Should return error when writing body before headers", func(t *testing.T) {
		var buf bytes.Buffer
		w := NewWriter(&buf)

		err := w.WriteStatusLine(StatusOK)
		require.NoError(t, err)

		n, err := w.WriteBody([]byte("Hello World!"))

		require.Error(t, err)
		assert.Equal(t, 0, n)
		assert.Contains(t, err.Error(), "invalid writer state")
	})
}
