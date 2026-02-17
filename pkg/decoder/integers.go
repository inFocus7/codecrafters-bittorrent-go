package decoder

import (
	"errors"
	"strconv"
	"strings"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

type integersDecoder struct{}

var _ utils.Decoder[int] = (*integersDecoder)(nil)

func (i *integersDecoder) GetEncodeType() utils.EncodeType {
	return utils.IntEncode
}

func (i *integersDecoder) Decode(bencodedString string) (int, error) {
	if len(bencodedString) < 3 {
		return 0, errors.New("invalid integer format")
	}

	content := bencodedString[1 : len(bencodedString)-1]

	// convert the string to base_10
	decodedInt, err := strconv.Atoi(content)
	if err != nil {
		return 0, err
	}

	if content[0] == '0' && decodedInt != 0 {
		return 0, errors.New("leading zeros are not allowed in bencoded integers")
	}
	if decodedInt == 0 && content[0] == '-' {
		return 0, errors.New("negative zero is not allowed in bencoded integers")
	}

	return decodedInt, nil
}

func (i *integersDecoder) IsType(bencodedString string) bool {
	return strings.HasPrefix(bencodedString, "i") && strings.HasSuffix(bencodedString, "e")
}
