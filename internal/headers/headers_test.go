package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHeaders(t *testing.T) {
	t.Run("Valid single header - without any whitespaces", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host:localhost:42069\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, len("Host:localhost:42069\r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Valid single header - whitespace before field value", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, len("Host: localhost:42069\r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Valid single header - trims surrounding whitespace from field value", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host:     localhost:42069     \r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, len("Host:     localhost:42069     \r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Valid many headers", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\nUser-Agent: test\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, "test", headers["user-agent"])
		assert.Equal(t, len("Host: localhost:42069\r\nUser-Agent: test\r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Valid header - empty", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		// explicit length, as we expect parser to only read single line separator in this case
		assert.Equal(t, 2, n)
		assert.True(t, done)
	})

	t.Run("Valid single header - hyphenated field name", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Content-Type: text/plain\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "text/plain", headers["content-type"])
		assert.Equal(t, len("Content-Type: text/plain\r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Valid single header - colon inside field value", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069", headers["host"])
		assert.Equal(t, len("Host: localhost:42069\r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Valid single header - whitespace-only field value", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host:     \r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "", headers["host"])
		assert.Equal(t, len("Host:     \r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Valid single header - no field value", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host:\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "", headers["host"])
		assert.Equal(t, len("Host:\r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Valid same header multiple times", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host: localhost:42069\r\nHost: 127.0.0.1\r\nHost: 192.168.0.1\r\n\r\n")

		n, done, err := headers.Parse(data)

		require.NoError(t, err)
		require.NotNil(t, headers)
		assert.Equal(t, "localhost:42069, 127.0.0.1, 192.168.0.1", headers["host"])
		assert.Equal(t, len("Host: localhost:42069\r\nHost: 127.0.0.1\r\nHost: 192.168.0.1\r\n\r\n"), n)
		assert.True(t, done)
	})

	t.Run("Invalid single header - whitespaces before field-name", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte(" Host: localhost:42069\r\n\r\n")

		_, _, err := headers.Parse(data)

		require.Error(t, err)
	})

	t.Run("Invalid single header - whitespaces between field-name and ':'", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host : localhost:42069\r\n\r\n")

		_, _, err := headers.Parse(data)

		require.Error(t, err)
		assert.EqualError(t, err, "Field name cannot include any whitespaces")
	})

	t.Run("Invalid single header - missing colon", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("Host localhost:42069\r\n\r\n")

		_, _, err := headers.Parse(data)

		require.Error(t, err)
	})

	t.Run("Invalid single header - empty field name", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte(": localhost:42069\r\n\r\n")

		_, _, err := headers.Parse(data)

		require.Error(t, err)
	})

	t.Run("Invalid single header - invalid character in field name", func(t *testing.T) {
		headers := NewHeaders()
		data := []byte("H@st: localhost:42069\r\n\r\n")

		_, _, err := headers.Parse(data)

		require.Error(t, err)
	})
}
