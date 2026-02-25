package encoder

import (
	"errors"

	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func Encode(data interface{}) ([]byte, error) {
	switch getType(data) {
	case types.ByteStringEncode:
		return encodeByteString(data)
	case types.IntEncode:
		return encodeInteger(data)
	case types.ListEncode:
		return encodeList(data)
	case types.DictEncode:
		return encodeDictionary(data)
	default:
		return nil, errors.New("unknown encoding type")
	}
}

func getType(data interface{}) types.EncodeType {
	if isByteString(data) {
		return types.ByteStringEncode
	}

	if isList(data) {
		return types.ListEncode
	}

	if isDictionary(data) {
		return types.DictEncode
	}

	if isInteger(data) {
		return types.IntEncode
	}

	return types.UnknownEncode
}
