package handshake

import (
	"fmt"
	"net"

	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

func Handshake(infoHash [20]byte, conn net.Conn, supportedExtensions []utils.Extension) (*utils.PeerHandshakeData, error) {
	handshakeData := &utils.PeerHandshakeData{
		InfoHash:   infoHash,
		PeerID:     utils.GeneratePeerID(),
		Extensions: map[utils.Extension]struct{}{},
	}
	for _, ext := range supportedExtensions {
		handshakeData.Extensions[ext] = struct{}{}
	}

	clientHandshake := utils.GeneratePeerHandshake(handshakeData)
	_, err := conn.Write(clientHandshake[:])
	if err != nil {
		return nil, fmt.Errorf("failed to send handshake: %w", err)
	}

	// get the handshake response
	handshakeResponse := make([]byte, 68)
	_, err = conn.Read(handshakeResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to read handshake response: %w", err)
	}

	remoteHandshake, err := utils.ParsePeerHandshake(handshakeResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to parse handshake response: %w", err)
	}

	return remoteHandshake, nil
}
