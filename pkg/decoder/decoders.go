package decoder

import (
	"errors"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

var (
	useStringForByteString = false
)

func Decode(bencodedString string) (any, int, error) {
	switch getType(bencodedString) {
	case utils.ByteStringEncode:
		return DecodeByteString(bencodedString)
	case utils.IntEncode:
		return DecodeInteger(bencodedString)
	case utils.ListEncode:
		return DecodeList(bencodedString)
	case utils.DictEncode:
		return DecodeDictionary(bencodedString)
	default:
		return nil, -1, errors.New("unknown encoding type")
	}
}

func getType(bencodedString string) utils.EncodeType {
	if IsByteString(bencodedString) {
		return utils.ByteStringEncode
	}

	if IsList(bencodedString) {
		return utils.ListEncode
	}

	if IsDictionary(bencodedString) {
		return utils.DictEncode
	}

	if IsInteger(bencodedString) {
		return utils.IntEncode
	}

	return utils.UnknownEncode
}
