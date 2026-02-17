package utils

type EncodeType int

const (
	IntEncode EncodeType = iota
	ByteStringEncode
	ListEncode
	DictEncode
	UnknownEncode
)

type Decoder[T any] interface {
	GetEncodeType() EncodeType
	Decode(string) (T, error)
	IsType(string) bool
}
