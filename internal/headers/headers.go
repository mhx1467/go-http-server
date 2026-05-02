package headers

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"github.com/mhx1467/httpfromtcp/internal/shared"
)

type Headers map[string]string

const FIELD_LINE_PARTS_SEP = ":"

var FIELD_NAME_REGEX = regexp.MustCompile("^[A-Za-z0-9!#$%&'*+\\-.^_`|~]+$")

func NewHeaders() Headers {
	return make(Headers)
}

func (h Headers) Get(key string) (string, error) {
	if len(key) == 0 {
		return "", fmt.Errorf("Key cannot be empty")
	}

	lowercaseKey := strings.ToLower(key)
	headerValue, ok := h[lowercaseKey]
	if !ok {
		return "", fmt.Errorf("Header %s does not exist", key)
	}

	return headerValue, nil
}

func (h Headers) Set(key string, value string) error {
	if len(key) == 0 {
		return fmt.Errorf("Key cannot be empty")
	}

	lowercaseKey := strings.ToLower(key)
	h[lowercaseKey] = value

	return nil

}

func (h Headers) Delete(key string) error {
	if key == "" {
		return fmt.Errorf("key cannot be empty")
	}

	lowercaseKey := strings.ToLower(key)
	delete(h, lowercaseKey)

	return nil
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {
	idx := bytes.Index(data, []byte(shared.CRLF))
	// incomplete chunk
	if idx == -1 {
		return 0, false, nil
	}

	// chunk begins with CRLF, meaning that we have no more data to check; we're done
	if idx == 0 {
		return len(shared.CRLF), true, nil
	}

	readStartIdx, readEndIdx := 0, idx
	totalBytesRead := 0
	for {
		dataToProcess := data[readStartIdx:readEndIdx]
		// as we perform CRLF lookup in our slice, we need to account for it in total bytes read
		totalBytesRead += len(dataToProcess) + len(shared.CRLF)

		dataString := string(dataToProcess)
		fieldName, fieldValue, err := parseSingleFieldLineString(dataString)
		if err != nil {
			return totalBytesRead, false, err
		}

		// merge existing field values; create new value if not yet encountered
		if val, ok := h[fieldName]; ok {
			h[fieldName] = strings.Join([]string{val, fieldValue}, ", ")
		} else {
			h[fieldName] = fieldValue
		}

		readStartIdx += len(dataString) + len(shared.CRLF)

		// check if we have any more field-lines or end of section
		nextNewFieldIdx := bytes.Index(data[readStartIdx:], []byte(shared.CRLF))
		if nextNewFieldIdx == -1 {
			break
		}

		// we've reached end of field-lines within same chunk
		if nextNewFieldIdx == 0 {
			totalBytesRead += len(shared.CRLF)
			return totalBytesRead, true, nil
		}

		readEndIdx += len(shared.CRLF) + nextNewFieldIdx

		// end of chunk content; no symbol for end of field lines encountered
		if readEndIdx <= readStartIdx {
			break
		}
	}

	return totalBytesRead, false, nil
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

	if match := FIELD_NAME_REGEX.Match([]byte(name)); !match {
		return "", fmt.Errorf("Invalid field name. Refer RFC 9110 section 5.1 and 5.6.2 for valid field-name format.")
	}

	lowerCaseName := strings.ToLower(name)

	return lowerCaseName, nil
}
func parseFieldValue(value string) (string, error) {
	return strings.TrimSpace(value), nil
}

func parseSingleFieldLineString(line string) (fieldName, fieldValue string, err error) {
	idx := strings.Index(line, FIELD_LINE_PARTS_SEP)
	if idx < 0 {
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
