package encoder

import "fmt"

func isByteString(data interface{}) bool {
	// allow for strings & raw byte slices to be encoded as byte strings
	if _, ok := data.(string); ok {
		return true
	}
	if _, ok := data.([]byte); ok {
		return true
	}
	return false
}

func encodeByteString(data interface{}) ([]byte, error) {
	// encoded byte strings are in the form "<length>:<content>"
	var content []byte
	if b, ok := data.([]byte); ok {
		content = b
	} else if s, ok := data.(string); ok {
		content = []byte(s)
	} else {
		return nil, fmt.Errorf("data is not a byte string")
	}

	return []byte(fmt.Sprintf("%d:%s", len(content), string(content))), nil
}
