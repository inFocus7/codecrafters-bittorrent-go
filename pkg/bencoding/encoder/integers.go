package encoder

import (
	"fmt"
)

func isInteger(data interface{}) bool {
	if _, ok := data.(int); ok { // why is '1' a float 64
		return true
	}
	if _, ok := data.(float64); ok {
		// if the float is equivalent to an int rep (i.e., no fractional), we can safely assume int
		if data.(float64) == float64(int(data.(float64))) {
			return true
		}
	}
	return false
}

func encodeInteger(data interface{}) ([]byte, error) {
	switch data.(type) {
	case float64:
		data = int(data.(float64))
	case int:
	// ok
	default:
		return nil, fmt.Errorf("data is not an integer")
	}

	return []byte(fmt.Sprintf("i%de", data)), nil
}
