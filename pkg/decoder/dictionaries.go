package decoder

import (
	"errors"
	"strings"
)

func DecodeDictionary(bencodedString string) (string, error) {
	return "", errors.New("dictionary decoder not implemented")
}

func IsDictionary(bencodedString string) bool {
	return strings.HasPrefix(bencodedString, "d")
}
