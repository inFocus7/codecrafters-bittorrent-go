package main

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/decoder"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/meta"
	"github.com/codecrafters-io/bittorrent-starter-go/utils"
)

func main() {
	command := os.Args[1]

	switch command {
	case "decode":
		bencodedValue := os.Args[2]
		if err := decodeCmd(bencodedValue); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	case "info":
		file := os.Args[2]
		if err := infoCmd(file); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	case "peers":
		file := os.Args[2]
		if err := peersCmd(file); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	case "handshake":
		file := os.Args[2]
		peer := os.Args[3]
		if err := handshakeCmd(file, peer); err != nil {
			fmt.Println(err)
			os.Exit(1)
		}
	default:
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}

func decodeCmd(bencodedString string) error {
	decoded, _, err := decoder.Decode(bencodedString)
	if err != nil {
		return err
	}

	jsonOutput, err := json.Marshal(decoded)
	if err != nil {
		return fmt.Errorf("failed to marshal decoded value to JSON: %w", err)
	}
	fmt.Println(string(jsonOutput))

	return nil
}

func infoCmd(file string) error {
	// read file contents
	contents, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	torrentInfo, err := meta.GetMetadataFromTorrent(contents)
	if err != nil {
		return fmt.Errorf("failed to get metadata from torrent: %w", err)
	}

	infoHash, err := meta.GetInfoHash(torrentInfo)
	if err != nil {
		return fmt.Errorf("failed to get info hash: %w", err)
	}

	fmt.Printf("Tracker URL: %s\nLength: %d\nInfo Hash: %x\nPiece Length: %d\nPiece Hashes: %x\n", torrentInfo.Announce, *torrentInfo.Info.Length, infoHash, torrentInfo.Info.PieceLength, torrentInfo.Info.Pieces)
	return nil
}

func peersCmd(file string) error {
	contents, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	torrentInfo, err := meta.GetMetadataFromTorrent(contents)
	if err != nil {
		return fmt.Errorf("failed to get metadata from torrent: %w", err)
	}

	infoHash, err := meta.GetInfoHash(torrentInfo)
	if err != nil {
		return fmt.Errorf("failed to get info hash: %w", err)
	}

	trackerUrl := torrentInfo.Announce

	client := http.Client{
		Timeout: 30 * time.Second,
	}

	cid := utils.GeneratePeerID()

	params := url.Values{
		"port":       {"6881"},
		"uploaded":   {"0"},
		"downloaded": {"0"},
		"left":       {fmt.Sprintf("%d", *torrentInfo.Info.Length)},
		"compact":    {"1"},
	}
	requestUrl := trackerUrl + "?" + params.Encode()
	requestUrl = fmt.Sprintf("%s&info_hash=%s&peer_id=%s", requestUrl, utils.PercentEncode(infoHash[:]), utils.PercentEncode(cid[:]))

	resp, err := client.Get(requestUrl)
	if err != nil {
		return fmt.Errorf("failed to get peers from tracker: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			panic(err)
		}
	}(resp.Body)

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read peers response: %w", err)
	}

	// the response is a bencoded dictionary with two keys "interval" and "peers"
	decodedResp, _, err := decoder.Decode(string(responseBody))
	if err != nil {
		return fmt.Errorf("failed to decode peers response: %w", err)
	}

	mapDecodedResp, ok := decodedResp.(map[string]interface{})
	if !ok {
		return fmt.Errorf("decoded peers response is not a dictionary")
	}

	if val, ok := mapDecodedResp["failure reason"]; ok {
		valBytes, ok := val.(json.RawMessage)
		if !ok {
			return fmt.Errorf("failed to decode failure reason as json.RawMessage")
		}

		return fmt.Errorf("tracker returned failure reason: %s", string(valBytes))
	}

	// todo: use interval val
	_, ok = mapDecodedResp["interval"].(int)
	if !ok {
		return fmt.Errorf("failed to decode interval as int")
	}

	peersMsg, ok := mapDecodedResp["peers"].(json.RawMessage)
	if !ok {
		return fmt.Errorf("failed to decode peers as string")
	}

	// strip raw quotes
	peersMsg = peersMsg[1 : len(peersMsg)-1]

	var peers []string
	// note, each peer is 6 bytes: 4 bytes for IP address and 2 bytes for port
	// todo: should do some NPE panic-protection
	for i := 0; i < len(peersMsg); i += 6 {
		ip, port := peersMsg[i:i+4], peersMsg[i+4:i+6]

		ipStr := fmt.Sprintf("%d.%d.%d.%d", ip[0], ip[1], ip[2], ip[3])
		portStr := fmt.Sprintf("%d", binary.BigEndian.Uint16(port))
		peers = append(peers, fmt.Sprintf("%s:%s", ipStr, portStr))
	}

	for _, peer := range peers {
		fmt.Println(peer)
	}

	return nil
}

func handshakeCmd(file, peer string) error {
	content, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("failed to read torrent file: %w", err)
	}

	torrentInfo, err := meta.GetMetadataFromTorrent(content)
	if err != nil {
		return fmt.Errorf("failed to get metadata from torrent: %w", err)
	}

	infoHash, err := meta.GetInfoHash(torrentInfo)
	if err != nil {
		return fmt.Errorf("failed to get info hash: %w", err)
	}

	dialer := &net.Dialer{
		Timeout:   30 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	conn, err := dialer.DialContext(context.Background(), "tcp", peer)
	if err != nil {
		return fmt.Errorf("failed to dial peer: %w", err)
	}
	defer func(Conn net.Conn) {
		err := Conn.Close()
		if err != nil {
			panic(err)
		}
	}(conn)

	clientHandshake := utils.GeneratePeerHandshake(&utils.PeerHandshakeData{
		InfoHash: infoHash,
		PeerID:   utils.GeneratePeerID(),
	})
	_, err = conn.Write(clientHandshake[:])
	if err != nil {
		return fmt.Errorf("failed to send handshake: %w", err)
	}

	// get the handshake response
	handshakeResponse := make([]byte, 68)
	_, err = conn.Read(handshakeResponse)
	if err != nil {
		return fmt.Errorf("failed to read handshake response: %w", err)
	}

	remoteHandshake, err := utils.ParsePeerHandshake(handshakeResponse)
	if err != nil {
		return fmt.Errorf("failed to parse handshake response: %w", err)
	}

	fmt.Printf("Peer ID: %x\n", remoteHandshake.PeerID[:])

	return nil
}
