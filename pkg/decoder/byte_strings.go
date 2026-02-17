package decoder

import (
	"errors"
	"strconv"
	"strings"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

type byteStringDecoder struct{}

var _ utils.Decoder[string] = (*byteStringDecoder)(nil)

func (bs *byteStringDecoder) GetEncodeType() utils.EncodeType {
	return utils.ByteStringEncode
}

func (bs *byteStringDecoder) IsType(bencodedString string) bool {
	if len(bencodedString) < 1 {
		return false
	}

	return bencodedString[0] >= '0' && bencodedString[0] <= '9'
}

func (bs *byteStringDecoder) Decode(bencodedString string) (string, error) {
	splitBencodedString := strings.SplitN(bencodedString, ":", 2)

	length, err := strconv.Atoi(splitBencodedString[0])
	if err != nil {
		return "", err
	}

	if length != len(splitBencodedString[1]) {
		return "", errors.New("content length does not match length specified in bencoded string")
	}

	return splitBencodedString[1], nil
}
