package decoder

import (
	"errors"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

type Decoders struct {
	ByteStringDecoder *byteStringDecoder
	ListDecoder       *ListDecoder
	DictionaryDecoder *dictionariesDecoder
	IntegersDecoder   *integersDecoder
}

func NewDecoders() *Decoders {
	return &Decoders{
		ByteStringDecoder: &byteStringDecoder{},
		ListDecoder:       &ListDecoder{},
		DictionaryDecoder: &dictionariesDecoder{},
		IntegersDecoder:   &integersDecoder{},
	}
}

func (d *Decoders) Decode(bencodedString string) (any, error) {
	switch d.getType(bencodedString) {
	case utils.ByteStringEncode:
		return d.ByteStringDecoder.Decode(bencodedString)
	case utils.ListEncode:
		return d.ListDecoder.Decode(bencodedString)
	case utils.DictEncode:
		return d.DictionaryDecoder.Decode(bencodedString)
	case utils.IntEncode:
		return d.IntegersDecoder.Decode(bencodedString)
	default:
		return "", errors.New("malformed or unsupported bencoding")
	}
}

func (d *Decoders) getType(bencodedString string) utils.EncodeType {
	if d.ByteStringDecoder.IsType(bencodedString) {
		return d.ByteStringDecoder.GetEncodeType()
	}

	if d.ListDecoder.IsType(bencodedString) {
		return d.ListDecoder.GetEncodeType()
	}

	if d.DictionaryDecoder.IsType(bencodedString) {
		return d.DictionaryDecoder.GetEncodeType()
	}

	if d.IntegersDecoder.IsType(bencodedString) {
		return d.IntegersDecoder.GetEncodeType()
	}

	return utils.UnknownEncode
}
