package decoder

import (
	"errors"
	"strings"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

type ListDecoder struct{}

var _ utils.Decoder[string] = (*ListDecoder)(nil)

func (l *ListDecoder) GetEncodeType() utils.EncodeType {
	return utils.ListEncode
}

func (l *ListDecoder) Decode(encodedString string) (string, error) {
	return "", errors.New("list decoder not implemented")
}

func (l *ListDecoder) IsType(bencodedString string) bool {
	return strings.HasPrefix(bencodedString, "l") && strings.HasSuffix(bencodedString, "e")
}
