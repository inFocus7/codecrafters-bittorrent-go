package utils

import (
	"crypto/rand"
	"encoding/binary"
	"errors"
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

const KeepAlive = -1

type PeerMessage struct {
	Length []byte
	ID     PeerMessageID
	Data   []byte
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

type PeerHandshakeData struct {
	PeerID   [20]byte
	InfoHash [20]byte
}

func GeneratePeerHandshake(data *PeerHandshakeData) [68]byte {
	var out [68]byte

	out[0] = 19
	copy(out[1:], "BitTorrent protocol")
	// 8 reserved bytes (20:28)
	copy(out[28:], data.InfoHash[:])
	copy(out[48:], data.PeerID[:])

	return out
}

func ParsePeerHandshake(handshake []byte) (*PeerHandshakeData, error) {
	if len(handshake) != 68 {
		return nil, errors.New("invalid handshake length")
	}

	return &PeerHandshakeData{
		InfoHash: [20]byte(handshake[28:48]),
		PeerID:   [20]byte(handshake[48:]),
	}, nil
}

func GeneratePeerID() [20]byte {
	id := make([]byte, 20)
	_, err := rand.Read(id)
	if err != nil {
		panic(err)
	}
	return [20]byte(id)
}
