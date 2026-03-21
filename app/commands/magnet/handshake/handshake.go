package handshake

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/core/download"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/encoder"
	"github.com/codecrafters-io/bittorrent-starter-go/utils"
	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func Handshake(conn net.Conn, extensions []types.Extension) (*types.ExtensionMessage, error) {
	handshake := types.HandshakeMessage{
		M: make(map[types.Extension]int),
	}
	for i, ext := range extensions {
		handshake.M[ext] = i + 1 // unique id for each extension
	}

	data, err := json.Marshal(handshake)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	extHandshakeMap := make(map[string]any)
	err = json.Unmarshal(data, &extHandshakeMap)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	bencodedHandshake, err := encoder.Encode(extHandshakeMap)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	payload := make([]byte, 1+len(bencodedHandshake))
	payload[0] = 0
	copy(payload[1:], bencodedHandshake)

	message := types.NewPeerMessage(types.ExtensionMessageID, payload)
	// send message
	err = download.SendMessage(conn, message)
	if err != nil {
		return nil, err
	}

	// receive extension handshake response
	extMessage, err := utils.WaitForMessage(conn, 15*time.Second, types.ExtensionMessageID)
	if err != nil {
		return nil, err
	}
	return &types.ExtensionMessage{
		ID:   extMessage.Data[0],
		Data: extMessage.Data[1:],
	}, nil
}
