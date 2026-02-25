package parser

import (
	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func ParseMagnetLink(url string) (*types.MagnetParams, error) {
	return types.ParseMagnetLink(url)
}
