package types

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	url2 "net/url"
	"strconv"
	"strings"
)

type EncodeType int

const (
	IntEncode EncodeType = iota
	ByteStringEncode
	ListEncode
	DictEncode
	UnknownEncode
)

type PeerMessageID byte

const (
	Choke PeerMessageID = iota
	Unchoke
	Interested
	NotInterested
	Have
	Bitfield
	Request
	Piece
	Cancel
)

const ExtensionMessageID = 20

const KeepAlive = -1

type MetadataExtensionMessageType int

const (
	MetadataRequestMessage MetadataExtensionMessageType = iota
	MetadataDataMessage
	MetadataRejectMessage
)

type PeerMessage struct {
	Length []byte
	ID     PeerMessageID
	Data   []byte
}

type ExtensionMessage struct {
	ID   byte
	Data []byte
}

func NewPeerMessage(id PeerMessageID, data []byte) *PeerMessage {
	length := make([]byte, 4) // length should be data size + 1 byte for message ID
	binary.BigEndian.PutUint32(length, uint32(len(data)+1))

	return &PeerMessage{
		Length: length,
		ID:     id,
		Data:   data,
	}
}

type File struct {
	// The length of the file in bytes.
	Length int `json:"length"`
	// List of UTF-8 encoded strings corresponding to subdirectory names, the last being the file name.
	// If empty, it is an error.
	Path []string `json:"path"`
}

type TorrentInfo struct {
	// UTF-8 encoded string representing the suggested name to save the file (single-file torrents) or directory (multi-file torrents)
	Name string `json:"name"`
	// Number of bytes in each piece the file is split into.
	// On transfer, files are split into fixed-size pieces of the same length (except the last one, which may be shorter)
	// Usually a power of 2 (most commonly 2^18 = 256 K).
	PieceLength int `json:"piece_length"`
	// A string whose length is a multiple of 20.
	// Raw binary bytes for encoding back to bencode
	Pieces []byte `json:"-"`
	// Hex-encoded pieces for JSON output
	PiecesHex string `json:"pieces"`
	// Optional: Used for single-file torrents.
	// The length of the file in bytes.
	Length *int `json:"length,omitempty"`
	// Optional: Used for multi-file torrents.
	Files []File `json:"files"`
}

// MetaInfo is the structure for torrent metadata
type MetaInfo struct {
	Announce string      `json:"announce"`
	Info     TorrentInfo `json:"info"`
}

func (mi *MetaInfo) Validate() error {
	isSingleFile := mi.IsSingleFile()
	isMultiFile := mi.IsMultiFile()

	if (isSingleFile && isMultiFile) || (!isSingleFile && !isMultiFile) {
		return errors.New("torrent must be single-file or multi-file")
	}

	return nil
}

func (mi *MetaInfo) IsSingleFile() bool {
	return mi.Info.Length != nil
}

func (mi *MetaInfo) IsMultiFile() bool {
	return len(mi.Info.Files) > 0
}

type Extension string

const (
	ExtensionMetadata Extension = "ut_metadata"
	PeerExchange      Extension = "ut_pex"
	DontHave          Extension = "ut_donthave"
	UploadOnly        Extension = "upload_only"
)

type PeerHandshakeData struct {
	PeerID     [20]byte
	InfoHash   [20]byte
	Extensions map[Extension]struct{}
}

func GeneratePeerHandshake(data *PeerHandshakeData) [68]byte {
	var out [68]byte

	out[0] = 19
	copy(out[1:], "BitTorrent protocol")
	// 8 reserved bytes (20:28)
	if data.Extensions != nil {
		if _, ok := data.Extensions[ExtensionMetadata]; ok {
			// 00000000 00000000 00000000 00000000 00000000 00000000 00000000 00000000
			// the 20th bit from right should be set to 1
			out[25] |= 1 << 4
		}
	}
	copy(out[28:], data.InfoHash[:])
	copy(out[48:], data.PeerID[:])

	return out
}

type HandshakeMessage struct {
	M      map[Extension]int `json:"m,omitempty"`
	P      int               `json:"p,omitempty"`      // local tcp listening port
	V      string            `json:"v,omitempty"`      // client name & version utf-8 str
	YourIP string            `json:"yourip,omitempty"` // compact rep of local ip
	IPv6   *[16]byte         `json:"ipv6,omitempty"`   // optional if peer has ipv6
	IPv4   *[4]byte          `json:"ipv4,omitempty"`   // optional if peer has ipv4
	ReqQ   int               `json:"reqq,omitempty"`   // number of outstanding requests client supports without dropping
}

func ParsePeerHandshake(handshake []byte) (*PeerHandshakeData, error) {
	if len(handshake) != 68 {
		return nil, errors.New("invalid handshake length")
	}

	peerHandshake := &PeerHandshakeData{
		InfoHash:   [20]byte(handshake[28:48]),
		PeerID:     [20]byte(handshake[48:]),
		Extensions: make(map[Extension]struct{}),
	}

	// check if metadata extension is enabled (20th bit from right of 8 reserved bytes)
	if handshake[25]&(1<<4) != 0 {
		peerHandshake.Extensions[ExtensionMetadata] = struct{}{}
	}

	return peerHandshake, nil
}

func GeneratePeerID() [20]byte {
	id := make([]byte, 20)
	_, err := rand.Read(id)
	if err != nil {
		panic(err)
	}
	return [20]byte(id)
}

type ExactTopic string

func ToExactTopicArray(topics []string) []ExactTopic {
	exactTopics := make([]ExactTopic, len(topics))
	for i, topic := range topics {
		exactTopics[i] = ExactTopic(topic)
	}
	return exactTopics
}

func UnsupportedExactTopicType(t string) error {
	return fmt.Errorf("unsupported exact topic type: %s", t)
}

func (et ExactTopic) Data(decode bool) ([]byte, error) {
	lastIdx := strings.LastIndex(string(et), ":") // find last
	if lastIdx == -1 {
		return nil, errors.New("invalid exact topic format")
	}
	topicType, topicData := string(et[:lastIdx]), string(et[lastIdx+1:])

	topicTypeStripUrn, ok := strings.CutPrefix(topicType, "urn:")
	if !ok {
		return nil, errors.New("invalid exact topic format")
	}

	switch topicTypeStripUrn {
	case "tree:tiger", "sha1", "bitprint", "ed2k", "aich", "kzhash", "btmh", "md5":
		return nil, UnsupportedExactTopicType(topicTypeStripUrn)
	case "btih":
		if decode {
			decodedInfo, err := hex.DecodeString(topicData)
			if err != nil {
				return nil, err
			}
			return decodedInfo, nil
		}
		return []byte(topicData), nil
	default:
		return nil, fmt.Errorf("unknown exact topic type: %s", topicTypeStripUrn)
	}
}

type MagnetParams struct {
	// xt is not fully correct, technically, it can be ^xt(.[0-9]+)? for []string. for the challenge, we're only focusing on one
	ExactTopic       []ExactTopic `json:"xt"`
	DisplayName      string       `json:"dn,omitempty"`
	ExactLength      int          `json:"xl,omitempty"`
	AddressTracker   string       `json:"tr,omitempty"`
	WebSeed          string       `json:"ws,omitempty"`
	AcceptableSource string       `json:"as,omitempty"`
	ExactSource      string       `json:"xs,omitempty"`
	KeywordTopic     string       `json:"kt,omitempty"`
	ManifestTopic    string       `json:"mt,omitempty"`
	SelectOnly       []string     `json:"so,omitempty"`
	Peer             string       `json:"x.pe,omitempty"` // does json support period? or should i format to x_pe?
}

// ParseMagnetLink parses a magnet link into a MagnetParams struct
// It keeps the raw values. Use [MagnetLink].Decode to decode them into more useful types
func ParseMagnetLink(url string) (*MagnetParams, error) {
	if url == "" {
		return nil, errors.New("magnet link cannot be empty")
	}
	if !strings.HasPrefix(url, "magnet:?") {
		return nil, errors.New("invalid magnet link format (missing 'magnet:?')")
	}

	parsedUrl, err := url2.Parse(url)
	if err != nil {
		return nil, err
	}

	// could also marshal->unmarshal the query into MagnetParams, which would be simpler,
	// but because query values are generic, they are []string, meaning we'd need to have MagnetParams
	// assume []string for all its values. I don't want that little quirk, so I'm manually parsing.
	params := &MagnetParams{}
	query := parsedUrl.Query()

	if xt, ok := query["xt"]; ok {
		params.ExactTopic = []ExactTopic{
			ExactTopic(xt[0]),
		}
	} else {
		// check if it has xt.\d+
		containsMulti := false
		for i := 1; ; i++ {
			if xt, ok := query["xt."+string(rune(i))]; ok {
				params.ExactTopic = append(params.ExactTopic, ToExactTopicArray(xt)...)
				containsMulti = true
			} else {
				break // reached the end of the query
			}
		}

		if !containsMulti {
			return nil, errors.New("missing 'xt' query parameter")
		}
	}
	if dn, ok := query["dn"]; ok {
		params.DisplayName = dn[0]
	}
	if xl, ok := query["xl"]; ok {
		if xlInt, err := strconv.Atoi(xl[0]); err == nil {
			params.ExactLength = xlInt
		} else {
			return nil, errors.New("invalid 'xl' query parameter")
		}
	}
	if tr, ok := query["tr"]; ok {
		params.AddressTracker = tr[0]
	}
	if ws, ok := query["ws"]; ok {
		params.WebSeed = ws[0]
	}
	if as, ok := query["as"]; ok {
		params.AcceptableSource = as[0]
	}
	if xs, ok := query["xs"]; ok {
		params.ExactSource = xs[0]
	}
	if kt, ok := query["kt"]; ok {
		params.KeywordTopic = kt[0]
	}
	if mt, ok := query["mt"]; ok {
		params.ManifestTopic = mt[0]
	}
	if so, ok := query["so"]; ok {
		params.SelectOnly = so
	}
	if xpe, ok := query["x.pe"]; ok {
		params.Peer = xpe[0]
	}

	return params, nil
}

func (mp *MagnetParams) ToMetaInfo() (*MetaInfo, error) {
	return &MetaInfo{
		Announce: mp.AddressTracker,
		Info: TorrentInfo{
			Name:   mp.DisplayName,
			Length: &mp.ExactLength,
		},
	}, nil
}

type MetadataResponse struct {
	MsgType   int `json:"msg_type"`
	Piece     int `json:"piece"`
	TotalSize int `json:"total_size"`
}
