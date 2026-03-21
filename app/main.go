package main

import (
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/core/decode"
	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/core/download"
	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/core/handshake"
	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/core/info"
	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/core/peers"
	magnetHandshake "github.com/codecrafters-io/bittorrent-starter-go/app/commands/magnet/handshake"
	"github.com/codecrafters-io/bittorrent-starter-go/app/commands/magnet/parser"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/decoder"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/encoder"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/meta"
	"github.com/codecrafters-io/bittorrent-starter-go/utils"
	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

// todo use cobra or some other cli helper for nicer configuration of commands
func main() {
	command := os.Args[1]

	switch command {
	case "decode":
		bencodedValue := os.Args[2]
		out, err := decode.Decode(bencodedValue)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Println(string(out))
	case "info":
		file := os.Args[2]
		torrentInfo, infoHash, err := info.Info(file)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Printf("Tracker URL: %s\nLength: %d\nInfo Hash: %x\nPiece Length: %d\nPiece Hashes: %x\n", torrentInfo.Announce, *torrentInfo.Info.Length, infoHash, torrentInfo.Info.PieceLength, torrentInfo.Info.Pieces)
	case "peers":
		file := os.Args[2]

		torrentInfo, infoHash, err := info.Info(file)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		_, outPeers, err := peers.Peers(torrentInfo, infoHash)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		for _, peer := range outPeers {
			fmt.Println(peer)
		}
	case "handshake":
		file := os.Args[2]
		peer := os.Args[3]

		_, infoHash, err := info.Info(file)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		conn, err := utils.DialPeer(peer)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer func(conn net.Conn) {
			err := conn.Close()
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}(conn)

		handshakeData, err := handshake.Handshake(infoHash, conn, nil)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Printf("Peer ID: %x\n", handshakeData.PeerID[:])
	case "download_piece":
		// command will be called like: download_piece -o <output> <file> <piece_index>
		output := os.Args[3] // arg 2 is '-o'.
		file := os.Args[4]
		pieceIndexStr := os.Args[5]

		pieceIndex, err := strconv.Atoi(pieceIndexStr)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		torrentInfo, infoHash, err := info.Info(file)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		_, outPeers, err := peers.Peers(torrentInfo, infoHash)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if len(outPeers) == 0 {
			fmt.Println("No peers found")
			os.Exit(1)
		}

		chosenPeer := outPeers[0]

		conn, err := utils.DialPeer(chosenPeer)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer func(conn net.Conn) {
			err := conn.Close()
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}(conn)

		_, err = handshake.Handshake(infoHash, conn, nil)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		err = download.GetInitialBitfield(conn)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		err = download.SendInterest(conn)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		_, err = utils.WaitForMessage(conn, 15*time.Second, types.Unchoke)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		piece, pieceSize, err := download.GetPieceInfo(torrentInfo, pieceIndex)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		data, err := download.DownloadPiece(conn, piece, pieceSize, pieceIndex)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		err = os.WriteFile(output, data, 0644)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	case "download": // for full download
		output := os.Args[3] // arg 2 is '-o'.
		file := os.Args[4]

		torrentInfo, infoHash, err := info.Info(file)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		_, outPeers, err := peers.Peers(torrentInfo, infoHash)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if len(outPeers) == 0 {
			fmt.Println("No peers found")
			os.Exit(1)
		}

		pieces, payloads, err := download.GetPiecesInfo(torrentInfo)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		conns := make([]net.Conn, len(outPeers))
		defer func() {
			for _, conn := range conns {
				err := conn.Close()
				if err != nil {
					fmt.Println(err)
					os.Exit(1)
				}
			}
		}()

		for i, peer := range outPeers {
			conn, err := utils.DialPeer(peer)
			if err != nil {
				fmt.Println(err)
				continue
			}

			conns[i] = conn
			_, err = handshake.Handshake(infoHash, conn, nil)
			if err != nil {
				fmt.Println(err)
				continue
			}

			err = download.GetInitialBitfield(conn)
			if err != nil {
				fmt.Println(err)
				continue
			}

			err = download.SendInterest(conn)
			if err != nil {
				fmt.Println(err)
				continue
			}

			_, err = utils.WaitForMessage(conn, 15*time.Second, types.Unchoke)
			if err != nil {
				fmt.Println(err)
				continue
			}
		}

		mergedData := make([]byte, *torrentInfo.Info.Length)

		// using first connection for simplicity.
		// todo: should look into worker pool management to allow N workers (connections) to pick up M pieces with retry.
		// 	i'm pretty bad at concurrency management aside from simple mutex/locking handling.
		// 	maybe after going through the redis codecrafters, i'll get more practice with concurrency (e.g. through pub/sub) :crossed_fingers:
		conn := conns[0]
		for i, piece := range pieces {
			data, err := download.DownloadPiece(conn, piece, payloads[i], i)
			if err != nil {
				fmt.Println(err)
				continue
			}

			// place data in the appropriate place based on piece index
			offset := i * torrentInfo.Info.PieceLength
			copy(mergedData[offset:], data)
		}

		err = os.WriteFile(output, mergedData, 0644)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	case "magnet_parse":
		url := os.Args[2]
		params, err := parser.ParseMagnetLink(url)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		infoHash, err := params.ExactTopic[0].Data(false)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		fmt.Printf("Tracker URL: %s\nInfo Hash: %s\n", params.AddressTracker, infoHash)
	case "magnet_handshake":
		url := os.Args[2]
		params, err := parser.ParseMagnetLink(url)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		torrentInfo, err := params.ToMetaInfo()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		infoHash, err := params.ExactTopic[0].Data(true)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if len(infoHash) != 20 {
			fmt.Println("Invalid info hash length")
		}
		ih := [20]byte{}
		copy(ih[:], infoHash)

		_, outPeers, err := peers.Peers(torrentInfo, ih)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if len(outPeers) == 0 {
			fmt.Println("No peers found")
			os.Exit(1)
		}

		conn, err := utils.DialPeer(outPeers[0])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer func() {
			if err := conn.Close(); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}()

		peerData, err := handshake.Handshake(ih, conn, []types.Extension{types.ExtensionMetadata})
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// sending bitfield message safe to ignore (for now)

		err = download.GetInitialBitfield(conn)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		var peerHandshake *types.HandshakeMessage
		if _, ok := peerData.Extensions[types.ExtensionMetadata]; ok {
			extMessage, err := magnetHandshake.Handshake(conn, []types.Extension{types.ExtensionMetadata})
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			// after we have payload we'll want a peer exchacnge handshake (should be sending message, and retrieving + checking its extension ids
			peerHandshake, err = utils.ParseExtensionMessage(extMessage)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}

		fmt.Printf("Peer ID: %x\n", peerData.PeerID)
		if peerHandshake != nil {
			fmt.Printf("Peer Metadata Extension ID: %d\n", peerHandshake.M[types.ExtensionMetadata])
		}
	case "magnet_info":
		url := os.Args[2]
		params, err := parser.ParseMagnetLink(url)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		torrentInfo, err := params.ToMetaInfo()
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		infoHash, err := params.ExactTopic[0].Data(true)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if len(infoHash) != 20 {
			fmt.Println("Invalid info hash length")
		}
		ih := [20]byte{}
		copy(ih[:], infoHash)

		_, outPeers, err := peers.Peers(torrentInfo, ih)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		if len(outPeers) == 0 {
			fmt.Println("No peers found")
			os.Exit(1)
		}

		conn, err := utils.DialPeer(outPeers[0])
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		defer func() {
			if err := conn.Close(); err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}()

		peerData, err := handshake.Handshake(ih, conn, []types.Extension{types.ExtensionMetadata})
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// sending bitfield message safe to ignore (for now)

		err = download.GetInitialBitfield(conn)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		var peerHandshake *types.HandshakeMessage
		if _, ok := peerData.Extensions[types.ExtensionMetadata]; ok {
			extMessage, err := magnetHandshake.Handshake(conn, []types.Extension{types.ExtensionMetadata})
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
			// after we have payload we'll want a peer exchacnge handshake (should be sending message, and retrieving + checking its extension ids
			peerHandshake, err = utils.ParseExtensionMessage(extMessage)
			if err != nil {
				fmt.Println(err)
				os.Exit(1)
			}
		}

		if peerHandshake == nil {
			fmt.Println("Peer does not support metadata extension")
			os.Exit(1)
		}

		// send metadata request message [peerExtensionMessageId, content...]
		msgPayload := map[string]any{ // should make into a defined struct, but code is already pretty ugly so will want to do major refactoring...
			"msg_type": int(types.MetadataRequestMessage),
			"piece":    0,
		}
		bencodedMsgPayload, err := encoder.Encode(msgPayload)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		payload := make([]byte, len(bencodedMsgPayload)+1)
		peerExtensionID := peerHandshake.M[types.ExtensionMetadata]
		payload[0] = byte(peerExtensionID)
		copy(payload[1:], bencodedMsgPayload)
		reqMessage := types.NewPeerMessage(types.ExtensionMessageID, payload)
		if downloadErr := download.SendMessage(conn, reqMessage); downloadErr != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		// todo: get response
		dataResp, err := utils.WaitForMessage(conn, 15*time.Second, types.ExtensionMessageID)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		decodedResp, offset, err := decoder.Decode(string(dataResp.Data[1:])) // skipping first byte which is the peer extension id
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		jsonDecodedResp, err := json.Marshal(decodedResp)
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
		var resp types.MetadataResponse
		if err := json.Unmarshal(jsonDecodedResp, &resp); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Println("decoded resp", string(jsonDecodedResp))
		fmt.Println("resp struct", resp)

		// using the offset, get the info dictionary data.
		metadataPieceContents := dataResp.Data[offset+1:]
		decodedMetadataPiece, _, err := decoder.Decode(string(metadataPieceContents))
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		torrentInfo.Info, err = meta.GetInfo(map[string]any{"info": decodedMetadataPiece})
		if err != nil {
			fmt.Println(err)
			os.Exit(1)
		}

		fmt.Printf("Decoded torrent info: %+v\n", torrentInfo)

		fmt.Printf("Tracker URL: %s\n", torrentInfo.Announce)
		fmt.Printf("Length: %d\n", *torrentInfo.Info.Length)
		fmt.Printf("Info Hash: %x\n", ih)
		fmt.Printf("Piece Length: %d\n", torrentInfo.Info.PieceLength)
		fmt.Printf("Piece Hashes: %x\n", torrentInfo.Info.Pieces)
	default:
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}
