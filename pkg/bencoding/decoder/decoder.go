package decoder

import (
	"errors"

	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func Decode(bencodedString string) (any, int, error) {
	switch getType(bencodedString) {
	case types.ByteStringEncode:
		return decodeByteString(bencodedString)
	case types.IntEncode:
		return decodeInteger(bencodedString)
	case types.ListEncode:
		return decodeList(bencodedString)
	case types.DictEncode:
		return decodeDictionary(bencodedString)
	default:
		return nil, -1, errors.New("unknown encoding type")
	}
}

func getType(bencodedString string) types.EncodeType {
	if isByteString(bencodedString) {
		return types.ByteStringEncode
	}

	if isList(bencodedString) {
		return types.ListEncode
	}

	if isDictionary(bencodedString) {
		return types.DictEncode
	}

	if isInteger(bencodedString) {
		return types.IntEncode
	}

	return types.UnknownEncode
}
