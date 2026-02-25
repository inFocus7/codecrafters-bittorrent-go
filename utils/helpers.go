package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/core/decode"
	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

// PercentEncode performs a full percent encoding of an array (e.g. for info_hash query parameter)
func PercentEncode(b []byte) string {
	const hexdigits = "0123456789ABCDEF"
	out := make([]byte, 0, len(b)*3)
	for _, v := range b {
		out = append(out, '%', hexdigits[v>>4], hexdigits[v&0x0F])
	}
	return string(out)
}

func DialPeer(peer string) (net.Conn, error) {
	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	conn, err := dialer.DialContext(context.Background(), "tcp", peer)
	if err != nil {
		return nil, fmt.Errorf("failed to dial peer: %w", err)
	}
	// we do not close the connection here, it should be closed by the callers

	return conn, nil
}

func ParseExtensionMessage(peerMessage *types.ExtensionMessage) (*types.HandshakeMessage, error) {
	decodedData, err := decode.Decode(string(peerMessage.Data))
	if err != nil {
		return nil, err
	}

	var msg *types.HandshakeMessage
	if err = json.Unmarshal(decodedData, &msg); err != nil {
		return nil, err
	}

	return msg, nil
}
