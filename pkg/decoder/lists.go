package decoder

import (
	"os"

	"errors"
	"fmt"
	"strings"
)

// DecodeList decodes a bencoded list
// It returns the decoded list, the offset to the next character (if any), and an error
func DecodeList(bencodedString string) ([]interface{}, int, error) {
	fmt.Fprintln(os.Stderr, "decoding list: ", bencodedString)

	if len(bencodedString) < 2 {
		return nil, -1, errors.New("invalid list encoding format")
	}

	output := make([]interface{}, 0)
	ptr := 1 // skip the 'l'
	hasE := false
	for ptr < len(bencodedString) {
		if bencodedString[ptr] == 'e' {
			ptr++
			hasE = true
			break
		}

		fmt.Fprintln(os.Stderr, "parsing list element: ", string(bencodedString[ptr]))
		// parse the content
		val, offset, err := Decode(bencodedString[ptr:])
		if err != nil {
			return nil, -1, err
		}
		output = append(output, val)
		ptr += offset
	}

	if !hasE {
		return nil, -1, errors.New("missing 'e' at the end of the list")
	}

	return output, ptr, nil
}

func IsList(bencodedString string) bool {
	return strings.HasPrefix(bencodedString, "l")
}
