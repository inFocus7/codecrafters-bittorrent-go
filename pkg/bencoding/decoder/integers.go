package decoder

import (
	"errors"
	"strconv"
	"strings"
)

// DecodeInteger decodes a bencoded integer
// It returns the decoded integer, the offset to the next character (if any), and an error
func decodeInteger(bencodedString string) (int, int, error) {
	if len(bencodedString) < 3 {
		return 0, -1, errors.New("invalid integer format")
	}

	// find the first 'e' to mark the end of the int
	endOfInt := strings.Index(bencodedString, "e")
	if endOfInt == -1 {
		return 0, -1, errors.New("integer bencoding missing 'e' terminator")
	}

	content := bencodedString[1:endOfInt]

	// convert the string to base_10
	decodedInt, err := strconv.Atoi(content)
	if err != nil {
		return 0, -1, err
	}

	if content[0] == '0' && decodedInt != 0 {
		return 0, -1, errors.New("leading zeros are not allowed in bencoded integers")
	}
	if decodedInt == 0 && content[0] == '-' {
		return 0, -1, errors.New("negative zero is not allowed in bencoded integers")
	}

	return decodedInt, endOfInt + 1, nil
}

func isInteger(bencodedString string) bool {
	return strings.HasPrefix(bencodedString, "i")
}
