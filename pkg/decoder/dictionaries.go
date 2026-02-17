package decoder

import (
	"errors"
	"strings"
)

func DecodeDictionary(bencodedString string) (map[string]interface{}, int, error) {
	keys := make([]string, 0)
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
		// check that it's a string
		if _, ok := key.(string); !ok {
			return nil, -1, errors.New("dictionary keys must be strings")
		}
		keys = append(keys, key.(string))
		// check that it's not a duplicate key
		// todo: SHOULD we fail here? or get its 'value' to continue parsing valid data
		if _, ok := res[key.(string)]; ok {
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
		res[key.(string)] = val
	}

	if !foundE {
		return nil, -1, errors.New("dictionary bencoding missing 'e' terminator")
	}
	// ensure the keys were in sorted order
	for i := 1; i < len(keys); i++ {
		if keys[i-1] > keys[i] {
			return nil, -1, errors.New("dictionary keys must be sorted lexiographically")
		}
	}

	return res, ptr, nil
	//return nil, -1, errors.New("dictionary decoder not implemented")
	// it's encoded as a dictionary, d<key1><value1>...<keyN><valueN>e
	// error if:
	// - duplicate value
	// - keys not sorted lexiographically
	// - key missing value
}

func IsDictionary(bencodedString string) bool {
	return strings.HasPrefix(bencodedString, "d")
}
