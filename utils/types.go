package utils

type EncodeType int

const (
	IntEncode EncodeType = iota
	ByteStringEncode
	ListEncode
	DictEncode
	UnknownEncode
)
