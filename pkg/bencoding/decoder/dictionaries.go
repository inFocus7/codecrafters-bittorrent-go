package decoder

import (
	"encoding/json"
	"errors"
	"strings"
)

func decodeDictionary(bencodedString string) (map[string]interface{}, int, error) {
	//keys := make([]string, 0)
	res := make(map[string]interface{})
	ptr := 1 // start at right of 'd'
	foundE := false
	for ptr < len(bencodedString) {
		// if at end, break
		if bencodedString[ptr] == 'e' {
			foundE = true
			ptr++
			break
		}

		// parse first (key)
		key, offset, err := Decode(bencodedString[ptr:])
		if err != nil {
			return nil, -1, err
		}
		ptr += offset
		// check that it's a raw message (underlying []byte for content, but unmarshals as normal string)
		if _, ok := key.(json.RawMessage); !ok {
			return nil, -1, errors.New("dictionary keys must be strings")
		}
		// cast the key to a string so it can be used as map value
		rawKey := key.(json.RawMessage)
		keyStr := string(rawKey[1 : len(rawKey)-1]) // strip raw quotes
		//keys = append(keys, keyStr)
		// check that it's not a duplicate key
		if _, ok := res[keyStr]; ok {
			return nil, -1, errors.New("duplicate dictionary key")
		}

		// parse next (value)
		if ptr >= len(bencodedString) {
			return nil, -1, errors.New("dictionary bencoding missing value")
		}
		val, offset, err := Decode(bencodedString[ptr:])
		if err != nil {
			return nil, -1, err
		}
		ptr += offset
		res[keyStr] = val
	}

	if !foundE {
		return nil, -1, errors.New("dictionary bencoding missing 'e' terminator")
	}
	// ensure the keys were in sorted order
	//for i := 1; i < len(keys); i++ {
	//	if keys[i-1] > keys[i] {
	//		return nil, -1, errors.New("dictionary keys must be sorted lexicographically")
	//	}
	//}

	return res, ptr, nil
}

func isDictionary(bencodedString string) bool {
	return strings.HasPrefix(bencodedString, "d")
}
