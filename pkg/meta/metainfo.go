package meta

import (
	"crypto/sha1"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/decoder"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/encoder"
	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func GetMetadataFromTorrent(contents []byte) (*types.MetaInfo, error) {
	decoded, _, err := decoder.Decode(string(contents))
	if err != nil {
		return nil, err
	}

	// it should be a bencoded dictionary
	vagueDict, ok := decoded.(map[string]interface{})
	if !ok {
		return nil, errors.New("decoded value is not a dictionary")
	}

	// parse the data into the utils.MetaInfo struct
	torrentInfo, err := toMetaInfo(vagueDict)
	if err != nil {
		return nil, err
	}

	if err := torrentInfo.Validate(); err != nil {
		return nil, err
	}

	return torrentInfo, nil
}

func GetInfoHash(mi *types.MetaInfo) ([20]byte, error) {
	// Convert TorrentInfo struct to expected bencoding map
	infoMap := map[string]interface{}{
		"name":         mi.Info.Name,
		"piece length": mi.Info.PieceLength,
		"pieces":       mi.Info.Pieces,
	}

	if mi.Info.Length != nil {
		infoMap["length"] = *mi.Info.Length
	}

	if len(mi.Info.Files) > 0 {
		infoMap["files"] = mi.Info.Files
	}

	bencodedInfo, err := encoder.Encode(infoMap)
	if err != nil {
		return [20]byte{}, err
	}
	return sha1.Sum(bencodedInfo), nil
}

func toMetaInfo(decoded map[string]interface{}) (*types.MetaInfo, error) {
	announce, err := getAnnouncement(decoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode announce: %v", err)
	}

	info, err := getInfo(decoded)
	if err != nil {
		return nil, fmt.Errorf("failed to decode info: %v", err)
	}

	return &types.MetaInfo{
		Announce: announce,
		Info:     info,
	}, nil
}

func getAnnouncement(decoded map[string]interface{}) (string, error) {
	announce, ok := decoded["announce"].(json.RawMessage)
	if !ok {
		return "", errors.New(fmt.Sprintf("announce is not a byte string, got %T", decoded["announce"]))
	}
	// strip raw quotes
	announceStripped := announce[1 : len(announce)-1]
	return string(announceStripped), nil
}

func getInfo(decoded map[string]interface{}) (types.TorrentInfo, error) {
	torrentInfo := types.TorrentInfo{}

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
		torrentInfo.Pieces = []byte(strippedPieces)
		torrentInfo.PiecesHex = fmt.Sprintf("%x", strippedPieces)
	}

	if length, ok := anyInfo["length"].(int); ok {
		torrentInfo.Length = &length
	}

	// todo: verify this works
	if files, ok := anyInfo["files"].([]interface{}); ok {
		torrentInfo.Files = make([]types.File, len(files))
		for i, file := range files {
			torrentInfo.Files[i] = types.File{Path: file.([]string)}
		}
	}

	return torrentInfo, nil
}
