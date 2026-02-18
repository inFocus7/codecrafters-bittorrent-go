package main

import (
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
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
		decodeCmd(bencodedValue)
	case "info":
		file := os.Args[2]
		infoCmd(file)
	case "peers":
		file := os.Args[2]
		peersCmd(file)
	default:
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}

func decodeCmd(bencodedString string) {
	decoded, _, err := decoder.Decode(bencodedString)
	if err != nil {
		fmt.Println(err)
		return
	}

	jsonOutput, err := json.Marshal(decoded)
	if err != nil {
		fmt.Println("Failed to marshal decoded value to JSON:", err)
		return
	}
	fmt.Println(string(jsonOutput))
}

func infoCmd(file string) {
	// read file contents
	contents, err := os.ReadFile(file)
	if err != nil {
		fmt.Println(err)
		return
	}

	torrentInfo, err := meta.GetMetadataFromTorrent(contents)
	if err != nil {
		fmt.Println(err)
		return
	}

	infoHash, err := meta.GetInfoHash(torrentInfo)
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Printf("Tracker URL: %s\nLength: %d\nInfo Hash: %x\nPiece Length: %d\nPiece Hashes: %x\n", torrentInfo.Announce, *torrentInfo.Info.Length, infoHash, torrentInfo.Info.PieceLength, torrentInfo.Info.Pieces)
}

func peersCmd(file string) {
	contents, err := os.ReadFile(file)
	if err != nil {
		fmt.Println(err)
		return
	}

	torrentInfo, err := meta.GetMetadataFromTorrent(contents)
	if err != nil {
		fmt.Println(err)
		return
	}

	infoHash, err := meta.GetInfoHash(torrentInfo)
	if err != nil {
		fmt.Println(err)
		return
	}

	trackerUrl := torrentInfo.Announce

	client := http.Client{
		Timeout: 30 * time.Second,
	}

	// todo: (1) is this performant + unique enough?
	// todo: (2) should i have an in-memory cache to avoid possible collisions? what happens if the same peer_id is reused in multiple downloads?
	cid := make([]byte, 20)
	if _, err := rand.Read(cid); err != nil {
		fmt.Println("Failed to generate random peer ID:", err)
		return
	}

	params := url.Values{
		"port":       {"6881"},
		"uploaded":   {"0"},
		"downloaded": {"0"},
		"left":       {fmt.Sprintf("%d", *torrentInfo.Info.Length)},
		"compact":    {"1"},
	}
	requestUrl := trackerUrl + "?" + params.Encode()
	requestUrl = fmt.Sprintf("%s&info_hash=%s&peer_id=%s", requestUrl, utils.PercentEncode(infoHash[:]), utils.PercentEncode(cid))

	resp, err := client.Get(requestUrl)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			panic(err)
		}
	}(resp.Body)

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	// the response is a bencoded dictionary with two keys "interval" and "peers"
	decodedResp, _, err := decoder.Decode(string(responseBody))
	if err != nil {
		fmt.Println(err)
		return
	}

	mapDecodedResp, ok := decodedResp.(map[string]interface{})
	if !ok {
		fmt.Println("Failed to decode response as map[string]interface{}")
		return
	}

	if val, ok := mapDecodedResp["failure reason"]; ok {
		valBytes, ok := val.(json.RawMessage)
		if !ok {
			fmt.Println("Failed to decode failure reason as json.RawMessage")
			return
		}
		fmt.Println(string(valBytes))
		return
	}

	// todo: use interval val
	_, ok = mapDecodedResp["interval"].(int)
	if !ok {
		fmt.Println("Failed to decode interval as int")
		return
	}

	peersMsg, ok := mapDecodedResp["peers"].(json.RawMessage)
	if !ok {
		fmt.Printf("Failed to decode peers as string")
		return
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
}
