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
)

func WaitForExtensionHandshake(conn net.Conn, timeout time.Duration) (*utils.PeerMessage, error) {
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

			if msg.ID == utils.ExtensionMessageID {
				return msg, nil
			}

			// avoid blowing up server
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func Handshake(conn net.Conn, extensions []utils.Extension) (*utils.PeerHandshakeData, error) {
	handshake := utils.HandshakeMessage{
		M: make(map[utils.Extension]int),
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

	message := utils.NewPeerMessage(utils.ExtensionMessageID, payload)
	// send message
	err = download.SendMessage(conn, message)
	if err != nil {
		return nil, err
	}

	// receive extension handshake response
	//_, err = WaitForExtensionHandshake(conn, 15*time.Second)
	//if err != nil {
	//	return nil, err
	//}

	return nil, nil
}
