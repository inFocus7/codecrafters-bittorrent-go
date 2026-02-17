package decoder

import (
	"errors"
	"strconv"
	"strings"
)

func IsByteString(bencodedString string) bool {
	if len(bencodedString) < 1 {
		return false
	}

	return bencodedString[0] >= '0' && bencodedString[0] <= '9'
}

// DecodeByteString decodes a bencoded byte string
// It returns the decoded string, the offset to the next character (if any), and an error
func DecodeByteString(bencodedString string) (string, int, error) {
	splitBencodedString := strings.SplitN(bencodedString, ":", 2)

	length, err := strconv.Atoi(splitBencodedString[0])
	if err != nil {
		return "", -1, err
	}

	if length < 0 {
		return "", -1, errors.New("negative content length is not allowed")
	}
	if length > len(splitBencodedString[1]) {
		return "", -1, errors.New("content length overflow")
	}

	content := splitBencodedString[1][:length]

	offset := len(splitBencodedString[0]) + 1 + length
	return content, offset, nil
}
