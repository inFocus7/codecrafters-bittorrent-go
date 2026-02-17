package decoder

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
)

func isByteString(bencodedString string) bool {
	if len(bencodedString) < 1 {
		return false
	}

	return bencodedString[0] >= '0' && bencodedString[0] <= '9'
}

// DecodeByteString decodes a bencoded byte string
// It returns the decoded string, the offset to the next character (if any), and an error
func decodeByteString(bencodedString string) (json.RawMessage, int, error) {
	splitBencodedString := strings.SplitN(bencodedString, ":", 2)

	length, err := strconv.Atoi(splitBencodedString[0])
	if err != nil {
		return nil, -1, err
	}

	if length < 0 {
		return nil, -1, errors.New("negative content length is not allowed")
	}
	if length > len(splitBencodedString[1]) {
		return nil, -1, errors.New("content length overflow")
	}

	// Get raw bytes and manually add quotes to preserve binary data
	rawBytes := []byte(splitBencodedString[1][:length])
	content := append([]byte(`"`), rawBytes...)
	content = append(content, []byte(`"`)...)

	offset := len(splitBencodedString[0]) + 1 + length
	return json.RawMessage(content), offset, nil
}
