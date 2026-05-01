package headers

import (
	"bytes"
	"fmt"
	"strings"
	"unicode"

	"github.com/mhx1467/httpfromtcp/internal/shared"
)

type Headers map[string]string

const FIELD_LINE_PARTS_SEP = ":"

func NewHeaders() Headers {
	return make(Headers)
}

func parseFieldName(name string) (string, error) {
	if len(name) < 1 {
		return "", fmt.Errorf("Field name cannot be empty")
	}

	for _, r := range name {
		if unicode.IsSpace(r) {
			return "", fmt.Errorf("Field name cannot include any whitespaces")
		}
	}

	return name, nil
}
func parseFieldValue(value string) (string, error) {
	trimmedVal := strings.TrimSpace(value)

	if len(trimmedVal) < 1 {
		return "", fmt.Errorf("Empty field value")
	}

	return trimmedVal, nil
}

func parseSingleFieldLineString(line string) (fieldName, fieldValue string, err error) {
	idx := strings.Index(line, FIELD_LINE_PARTS_SEP)
	if idx < 0 || idx > len(line) {
		return "", "", fmt.Errorf("Invalid field-line format. Expected format: <field-name>:OWS<field-value>OWS. Received: %s", line)
	}

	parts := []string{line[:idx], line[idx+1:]}

	fieldName, err = parseFieldName(parts[0])
	if err != nil {
		return "", "", err
	}

	fieldValue, err = parseFieldValue(parts[1])

	if err != nil {
		return "", "", err
	}

	return fieldName, fieldValue, nil
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte(shared.CRLF))
	if idx == -1 {
		return 0, false, nil
	}

	if idx == 0 {
		return len(shared.CRLF), true, nil
	}

	readStartIdx, readEndIdx := 0, idx
	totalBytesRead := 0
	for {
		dataToProcess := data[readStartIdx:readEndIdx]
		totalBytesRead += len(dataToProcess) + len(shared.CRLF)

		dataString := string(dataToProcess)
		fieldName, fieldValue, err := parseSingleFieldLineString(dataString)
		if err != nil {
			return totalBytesRead, false, err
		}

		h[fieldName] = fieldValue

		readStartIdx += len(dataString) + len(shared.CRLF)
		readEndIdx += len(shared.CRLF) + bytes.Index(data[readStartIdx:], []byte(shared.CRLF))

		if readStartIdx >= len(data) || readEndIdx >= len(data) || readEndIdx <= readStartIdx {
			break
		}
	}

	return totalBytesRead, false, nil
}
