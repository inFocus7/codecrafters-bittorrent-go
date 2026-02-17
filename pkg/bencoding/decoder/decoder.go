package decoder

import (
	"errors"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

func Decode(bencodedString string) (any, int, error) {
	switch getType(bencodedString) {
	case utils.ByteStringEncode:
		return decodeByteString(bencodedString)
	case utils.IntEncode:
		return decodeInteger(bencodedString)
	case utils.ListEncode:
		return decodeList(bencodedString)
	case utils.DictEncode:
		return decodeDictionary(bencodedString)
	default:
		return nil, -1, errors.New("unknown encoding type")
	}
}

func getType(bencodedString string) utils.EncodeType {
	if isByteString(bencodedString) {
		return utils.ByteStringEncode
	}

	if isList(bencodedString) {
		return utils.ListEncode
	}

	if isDictionary(bencodedString) {
		return utils.DictEncode
	}

	if isInteger(bencodedString) {
		return utils.IntEncode
	}

	return utils.UnknownEncode
}
