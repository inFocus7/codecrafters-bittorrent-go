package info

import (
	"fmt"
	"os"

	"github.com/codecrafters-io/bittorrent-starter-go/pkg/meta"
	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func Info(file string) (*types.MetaInfo, [20]byte, error) {
	var infoHash [20]byte

	// read file contents
	contents, err := os.ReadFile(file)
	if err != nil {
		return nil, infoHash, fmt.Errorf("failed to read file: %w", err)
	}

	torrentInfo, err := meta.GetMetadataFromTorrent(contents)
	if err != nil {
		return nil, infoHash, fmt.Errorf("failed to get metadata from torrent: %w", err)
	}

	infoHash, err = meta.GetInfoHash(torrentInfo)
	if err != nil {
		return torrentInfo, infoHash, fmt.Errorf("failed to get info hash: %w", err)
	}

	return torrentInfo, infoHash, nil
}
