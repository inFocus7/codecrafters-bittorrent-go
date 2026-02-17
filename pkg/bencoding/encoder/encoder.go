package encoder

import (
	"errors"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

func Encode(data interface{}) ([]byte, error) {
	switch getType(data) {
	case utils.ByteStringEncode:
		return encodeByteString(data)
	case utils.IntEncode:
		return encodeInteger(data)
	case utils.ListEncode:
		return encodeList(data)
	case utils.DictEncode:
		return encodeDictionary(data)
	default:
		return nil, errors.New("unknown encoding type")
	}
}

func getType(data interface{}) utils.EncodeType {
	if isByteString(data) {
		return utils.ByteStringEncode
	}

	if isList(data) {
		return utils.ListEncode
	}

	if isDictionary(data) {
		return utils.DictEncode
	}

	if isInteger(data) {
		return utils.IntEncode
	}

	return utils.UnknownEncode
}
