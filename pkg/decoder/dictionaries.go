package decoder

import (
	"errors"
	"strings"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

type dictionariesDecoder struct{}

var _ utils.Decoder[string] = (*dictionariesDecoder)(nil)

func (d *dictionariesDecoder) GetEncodeType() utils.EncodeType {
	return utils.DictEncode
}

func (d *dictionariesDecoder) Decode(bencodedString string) (string, error) {
	return "", errors.New("dictionary decoder not implemented")
}

func (d *dictionariesDecoder) IsType(bencodedString string) bool {
	return strings.HasPrefix(bencodedString, "d") && strings.HasSuffix(bencodedString, "e")
}
