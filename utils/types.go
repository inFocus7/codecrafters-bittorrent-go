package utils

import (
	"encoding/json"
	"errors"
	"fmt"
)

type EncodeType int

const (
	IntEncode EncodeType = iota
	ByteStringEncode
	ListEncode
	DictEncode
	UnknownEncode
)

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
	// It remains as an []byte to keep as binary encoding.
	// Meant to be subdivided into 20-byte chunks, each representing the SHA1 hash of the piece at the corresponding position.
	Pieces []byte `json:"pieces"`
	// Optional: Used for single-file torrents.
	// The length of the file in bytes.
	Length *int `json:"length"`
	// Optional: Used for multi-file torrents.
	Files []File `json:"files"`
}

// MetaInfo is the structure for torrent metadata
type MetaInfo struct {
	Announce string      `json:"announce"`
	Info     TorrentInfo `json:"info"`
}

func ToMetaInfo(decoded map[string]interface{}) (*MetaInfo, error) {
	announce, err := decodeAnnouncement(decoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode announce: %v", err)
	}

	info, err := decodeInfo(decoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode info: %v", err)
	}

	return &MetaInfo{
		Announce: announce,
		Info:     info,
	}, nil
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

// because of needing to use json.RawMessage for the byte strings (so unmarshal doesn't use base64 decoding causing tests to fail)
// any byte string data is stored as valid json (meaning enclosed in double quotes) and we need to accound for that when parsing.
func decodeAnnouncement(decoded map[string]interface{}) (string, error) {
	announce, ok := decoded["announce"].(json.RawMessage)
	if !ok {
		return "", errors.New(fmt.Sprintf("announce is not a byte string, got %T", decoded["announce"]))
	}
	// strip raw quotes
	announceStripped := announce[1 : len(announce)-1]
	return string(announceStripped), nil
}

func decodeInfo(decoded map[string]interface{}) (TorrentInfo, error) {
	torrentInfo := TorrentInfo{}

	anyInfo, ok := decoded["info"].(map[string]interface{})
	if !ok {
		return torrentInfo, errors.New("info is not a dictionary")
	}

	if name, ok := anyInfo["name"].(json.RawMessage); ok {
		strippedName := name[1 : len(name)-1]
		torrentInfo.Name = string(strippedName)
	}

	if pieceLength, ok := anyInfo["piece length"].(int); ok {
		torrentInfo.PieceLength = pieceLength
	}

	if pieces, ok := anyInfo["pieces"].(json.RawMessage); ok {
		strippedPieces := pieces[1 : len(pieces)-1]
		torrentInfo.Pieces = strippedPieces
	}

	if length, ok := anyInfo["length"].(int); ok {
		torrentInfo.Length = &length
	}

	// todo: verify this works
	if files, ok := anyInfo["files"].([]interface{}); ok {
		torrentInfo.Files = make([]File, len(files))
		for i, file := range files {
			torrentInfo.Files[i] = File{Path: file.([]string)}
		}
	}

	return torrentInfo, nil
}
