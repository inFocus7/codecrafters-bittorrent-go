package parser

import (
	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

func ParseMagnetLink(url string) (*utils.MagnetParams, error) {
	return utils.ParseMagnetLink(url)
}
