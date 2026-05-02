package response

import (
	"bytes"
	"testing"

	"github.com/mhx1467/httpfromtcp/internal/headers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWriteStatusLine(t *testing.T) {
	t.Run("Should write status line that includes HTTP tag with version", func(t *testing.T) {
		var buf bytes.Buffer

		err := WriteStatusLine(&buf, StatusOK)

		require.NoError(t, err)
		buffString := buf.String()
		assert.Contains(t, buffString, "HTTP/1.1")
	})

	t.Run("Should write status line that includes correct status code", func(t *testing.T) {
		var buf bytes.Buffer

		err := WriteStatusLine(&buf, StatusBadRequest)

		require.NoError(t, err)
		buffString := buf.String()
		assert.Contains(t, buffString, "HTTP/1.1 400")
	})

	t.Run("Status line that has empty space in case of status code without mapping", func(t *testing.T) {
		var buf bytes.Buffer

		err := WriteStatusLine(&buf, 1000)

		require.NoError(t, err)
		buffString := buf.String()
		assert.Equal(t, buffString, "HTTP/1.1 1000 \r\n")
	})

}

func TestWriteHeaders(t *testing.T) {
	t.Run("Should write header in format <field-name>:<WS><field-value>", func(t *testing.T) {
		var buf bytes.Buffer
		testHeaders := headers.NewHeaders()
		testHeaders.Set("Content-Type", "application/json")

		err := WriteHeaders(&buf, testHeaders)
		require.NoError(t, err)
		buffString := buf.String()
		assert.Equal(t, buffString, "content-type: application/json\r\n\r\n")
	})

	t.Run("Should write multiple headers in format <field-name>:<WS><field-value>", func(t *testing.T) {
		var buf bytes.Buffer
		testHeaders := headers.NewHeaders()
		testHeaders.Set("Content-Type", "application/json")
		testHeaders.Set("X-Powered-By", "Nerd Range")

		err := WriteHeaders(&buf, testHeaders)
		require.NoError(t, err)
		buffString := buf.String()
		assert.Equal(t, buffString, "content-type: application/json\r\nx-powered-by: Nerd Range\r\n\r\n")
	})

	t.Run("Should write only single CRLF for empty headers", func(t *testing.T) {
		var buf bytes.Buffer
		testHeaders := headers.NewHeaders()

		err := WriteHeaders(&buf, testHeaders)
		require.NoError(t, err)
		buffString := buf.String()
		assert.Equal(t, buffString, "\r\n")
	})
}
