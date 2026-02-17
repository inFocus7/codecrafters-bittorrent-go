package encoder

import "fmt"

func isInteger(data interface{}) bool {
	if _, ok := data.(int); ok {
		return true
	}
	return false
}

func encodeInteger(data interface{}) ([]byte, error) {
	data, ok := data.(int)
	if !ok {
		return nil, fmt.Errorf("data is not an integer")
	}

	return []byte(fmt.Sprintf("i%de", data)), nil
}
