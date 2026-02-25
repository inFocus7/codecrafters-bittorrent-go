package handshake

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/core/download"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/encoder"
	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func WaitForExtensionHandshake(conn net.Conn, timeout time.Duration) (*types.ExtensionMessage, error) {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			return nil, fmt.Errorf("timeout waiting for extension handshake message")
		default:
			msg, err := download.GetMessage(conn)
			if err != nil {
				return nil, err
			}

			if msg.ID == types.ExtensionMessageID {
				return &types.ExtensionMessage{
					ID:   msg.Data[0],
					Data: msg.Data[1:],
				}, nil
			}

			// avoid blowing up server
			time.Sleep(100 * time.Millisecond)
		}
	}
}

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
	extHandshakeMap := make(map[string]interface{})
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
	return WaitForExtensionHandshake(conn, 15*time.Second)
}
