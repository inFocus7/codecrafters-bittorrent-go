package encoder

import (
	"fmt"
	"sort"
)

func isDictionary(data interface{}) bool {
	if _, ok := data.(map[string]interface{}); ok {
		return true
	}
	return false
}

func encodeDictionary(data interface{}) ([]byte, error) {
	content, ok := data.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("data is not a dictionary")
	}

	// Bencode requires keys to be sorted alphabetically
	keys := make([]string, 0, len(content))
	for key := range content {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	out := []byte{'d'}
	for _, key := range keys {
		value := content[key]
		// encode key as byte string directly as we know what its type should be. if any issues arise, assume data corruption
		keyBytes, err := encodeByteString(key)
		if err != nil {
			return nil, err
		}
		valueBytes, err := Encode(value)
		if err != nil {
			return nil, err
		}
		out = append(out, keyBytes...)
		out = append(out, valueBytes...)
	}

	return append(out, 'e'), nil
}
