package encoder

import "fmt"

func isList(data any) bool {
	if _, ok := data.([]any); ok {
		return true
	}
	return false
}

func encodeList(data any) ([]byte, error) {
	list, ok := data.([]any)
	if !ok {
		return nil, fmt.Errorf("data is not a list")
	}

	elements := []byte{'l'}
	for _, item := range list {
		itemBytes, err := Encode(item)
		if err != nil {
			return nil, err
		}
		elements = append(elements, itemBytes...)
	}

	// enclose with terminator (e)
	return append(elements, 'e'), nil
}
