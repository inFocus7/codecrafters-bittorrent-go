package peers

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/decoder"
	"github.com/codecrafters-io/bittorrent-starter-go/utils"
	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

func Peers(torrentInfo *types.MetaInfo, infoHash [20]byte) (int, []string, error) {
	trackerUrl := torrentInfo.Announce

	client := http.Client{
		Timeout: 30 * time.Second,
	}

	cid := types.GeneratePeerID()

	// hacky...
	l := *torrentInfo.Info.Length
	if l == 0 {
		l = 1
	}
	params := url.Values{
		"port":       {"6881"},
		"uploaded":   {"0"},
		"downloaded": {"0"},
		"left":       {fmt.Sprintf("%d", l)},
		"compact":    {"1"},
	}
	requestUrl := trackerUrl + "?" + params.Encode()
	requestUrl = fmt.Sprintf("%s&info_hash=%s&peer_id=%s", requestUrl, utils.PercentEncode(infoHash[:]), utils.PercentEncode(cid[:]))

	resp, err := client.Get(requestUrl)
	if err != nil {
		return -1, nil, fmt.Errorf("failed to get peers from tracker: %w", err)
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			panic(err)
		}
	}(resp.Body)

	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return -1, nil, fmt.Errorf("failed to read peers response: %w", err)
	}

	// the response is a bencoded dictionary with two keys "interval" and "peers"
	decodedResp, _, err := decoder.Decode(string(responseBody))
	if err != nil {
		return -1, nil, fmt.Errorf("failed to decode peers response: %w", err)
	}

	mapDecodedResp, ok := decodedResp.(map[string]interface{})
	if !ok {
		return -1, nil, fmt.Errorf("decoded peers response is not a dictionary")
	}

	if val, ok := mapDecodedResp["failure reason"]; ok {
		valBytes, ok := val.(json.RawMessage)
		if !ok {
			return -1, nil, fmt.Errorf("failed to decode failure reason as json.RawMessage")
		}

		return -1, nil, fmt.Errorf("tracker returned failure reason: %s", string(valBytes))
	}

	interval, ok := mapDecodedResp["interval"].(int)
	if !ok {
		return -1, nil, fmt.Errorf("failed to decode interval as int")
	}

	peersMsg, ok := mapDecodedResp["peers"].(json.RawMessage)
	if !ok {
		return interval, nil, fmt.Errorf("failed to decode peers as string")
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

	return interval, peers, nil
}
