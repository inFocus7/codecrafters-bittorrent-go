package handshake

import (
	"fmt"
	"net"

	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func Handshake(infoHash [20]byte, conn net.Conn, supportedExtensions []types.Extension) (*types.PeerHandshakeData, error) {
	handshakeData := &types.PeerHandshakeData{
		InfoHash:   infoHash,
		PeerID:     types.GeneratePeerID(),
		Extensions: map[types.Extension]struct{}{},
	}
	for _, ext := range supportedExtensions {
		handshakeData.Extensions[ext] = struct{}{}
	}

	clientHandshake := types.GeneratePeerHandshake(handshakeData)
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

	remoteHandshake, err := types.ParsePeerHandshake(handshakeResponse)
	if err != nil {
		return nil, fmt.Errorf("failed to parse handshake response: %w", err)
	}

	return remoteHandshake, nil
}
