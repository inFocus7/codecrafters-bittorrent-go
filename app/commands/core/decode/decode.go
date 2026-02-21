package decode

import (
	"encoding/json"
	"fmt"

	"github.com/codecrafters-io/bittorrent-starter-go/pkg/bencoding/decoder"
)

func Decode(bencodedString string) ([]byte, error) {
	decoded, _, err := decoder.Decode(bencodedString)
	if err != nil {
		return nil, err
	}

	jsonOutput, err := json.Marshal(decoded)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal decoded value to JSON: %w", err)
	}

	return jsonOutput, nil
}
