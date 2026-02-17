package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/decoder"
	"github.com/codecrafters-io/bittorrent-starter-go/pkg/meta"
)

func main() {
	command := os.Args[1]

	if command == "decode" {
		bencodedValue := os.Args[2]

		decoded, _, err := decoder.Decode(bencodedValue)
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
	} else if command == "info" {
		file := os.Args[2]
		// read file contents
		contents, err := os.ReadFile(file)
		if err != nil {
			fmt.Println(err)
			return
		}

		decoded, _, err := decoder.Decode(string(contents))
		if err != nil {
			fmt.Println(err)
			return
		}

		// it should be a bencoded dictionary
		vagueDict, ok := decoded.(map[string]interface{})
		if !ok {
			fmt.Println("Decoded value is not a dictionary")
			return
		}

		// parse the data into the utils.MetaInfo struct
		torrentInfo, err := meta.ToMetaInfo(vagueDict)
		if err != nil {
			fmt.Println(err)
			return
		}

		if err := torrentInfo.Validate(); err != nil {
			fmt.Println(err)
			return
		}

		infoHash, err := meta.GetInfoHash(torrentInfo)
		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Printf("Tracker URL: %s\nLength: %d\nInfo Hash: %x\nPiece Length: %d\nPiece Hashes: %x\n", torrentInfo.Announce, *torrentInfo.Info.Length, infoHash, torrentInfo.Info.PieceLength, torrentInfo.Info.Pieces)
	} else {
		fmt.Println("Unknown command: " + command)
		os.Exit(1)
	}
}
