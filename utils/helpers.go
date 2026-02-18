package utils

// Used to do a full percent encoding of an array (e.g. for info_hash query parameter)
func PercentEncode(b []byte) string {
	const hexdigits = "0123456789ABCDEF"
	out := make([]byte, 0, len(b)*3)
	for _, v := range b {
		out = append(out, '%', hexdigits[v>>4], hexdigits[v&0x0F])
	}
	return string(out)
}
