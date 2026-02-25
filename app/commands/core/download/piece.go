package download

import (
	"crypto/sha1"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/codecrafters-io/bittorrent-starter-go/utils/types"
)

// todo may want to refactor since this makes more sense being in 'peers' pkg, naming-wise.

const sizePerBlock = 16 * 1024

func GetMessage(conn net.Conn) (*types.PeerMessage, error) {
	// first 4 bytes are the length prefix (how long the message is)
	lengthPrefix := make([]byte, 4)
	_, err := io.ReadFull(conn, lengthPrefix)
	if err != nil {
		return nil, err
	}

	// keep-alive message (length 0): skip and read next message
	totalLength := int(binary.BigEndian.Uint32(lengthPrefix))
	if totalLength == 0 {
		return GetMessage(conn)
	}

	// next byte is the message ID
	messageID := make([]byte, 1)
	_, err = io.ReadFull(conn, messageID)
	if err != nil {
		return nil, err
	}

	// lengthPrefix includes message ID (1 byte) and payload, so subtract 1
	payloadSize := totalLength - 1

	payload := make([]byte, payloadSize)
	_, err = io.ReadFull(conn, payload)
	if err != nil {
		return nil, err
	}

	return &types.PeerMessage{Length: lengthPrefix, ID: types.PeerMessageID(messageID[0]), Data: payload}, nil
}

func SendMessage(conn net.Conn, message *types.PeerMessage) error {
	_, err := conn.Write(message.Length)
	if err != nil {
		return err
	}
	id := []byte{byte(message.ID)}
	_, err = conn.Write(id)
	if err != nil {
		return err
	}
	_, err = conn.Write(message.Data)
	if err != nil {
		return err
	}
	return nil
}

func GetInitialBitfield(conn net.Conn) error {
	msg, err := GetMessage(conn)
	if err != nil {
		return err
	}

	if msg.ID != types.Bitfield {
		return fmt.Errorf("expected bitfield message, got %v", msg.ID)
	}

	//fmt.Println("Received initial bitfield message")
	//fmt.Println(msg.Data)
	/*
		Its payload is a bitfield with each index that downloader has sent set to one and the rest set to zero.
		Downloaders which don't have anything yet may skip the 'bitfield' message.
		The first byte of the bitfield corresponds to indices 0 - 7 from high bit to low bit, respectively.
		The next one 8-15, etc. Spare bits at the end are set to zero.
	*/

	return nil
}

func SendInterest(conn net.Conn) error {
	message := types.NewPeerMessage(types.Interested, nil)
	return SendMessage(conn, message)
}

func WaitForUnchoke(conn net.Conn, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case <-timer.C:
			return fmt.Errorf("timeout waiting for unchoke message")
		default:
			msg, err := GetMessage(conn)
			if err != nil {
				return err
			}

			if msg.ID == types.Unchoke {
				return nil
			}

			// avoid blowing up server
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func GetPieceInfo(info *types.MetaInfo, pieceIdx int) ([20]byte, int, error) {
	piece := [20]byte{}

	numPieces := len(info.Info.Pieces) / 20
	if pieceIdx < 0 || pieceIdx >= numPieces {
		return piece, 0, fmt.Errorf("piece index out of range")
	}

	piece = [20]byte(info.Info.Pieces[pieceIdx*20 : (pieceIdx+1)*20])

	pieceSize := info.Info.PieceLength
	// if last piece, size should be the remainder of file
	if pieceIdx == numPieces-1 {
		if rem := *info.Info.Length % info.Info.PieceLength; rem != 0 { // keep full-sized final piece
			pieceSize = rem
		}
	}

	return piece, pieceSize, nil
}

func GetPiecesInfo(info *types.MetaInfo) ([][20]byte, []int, error) {
	numPieces := len(info.Info.Pieces) / 20
	if numPieces == 0 {
		return nil, nil, fmt.Errorf("no pieces found")
	}

	pieces := make([][20]byte, numPieces)
	payloadSizes := make([]int, numPieces)
	for i := 0; i < numPieces; i++ {
		pieces[i] = [20]byte(info.Info.Pieces[i*20 : (i+1)*20])
		payloadSizes[i] = info.Info.PieceLength
		if i == numPieces-1 {
			payloadSizes[i] = *info.Info.Length % info.Info.PieceLength
		}
	}
	return pieces, payloadSizes, nil
}

func GetPayloadSizes(pieceSize int) ([]int, error) {
	var payloadSizes []int
	for i := 0; i < pieceSize; i += sizePerBlock {
		payloadSize := sizePerBlock
		if i+sizePerBlock > pieceSize {
			if mod := pieceSize % sizePerBlock; mod != 0 {
				payloadSize = mod
			}
		}
		payloadSizes = append(payloadSizes, payloadSize)
	}
	return payloadSizes, nil
}

func DownloadPiece(conn net.Conn, piece [20]byte, pieceSize int, pieceIndex int) ([]byte, error) {
	payloadSizes, err := GetPayloadSizes(pieceSize)
	if err != nil {
		return nil, err
	}

	// pipeline: send all request messages first
	for i, payloadSize := range payloadSizes {
		messageIndex := make([]byte, 4)
		binary.BigEndian.PutUint32(messageIndex, uint32(pieceIndex))
		offset := make([]byte, 4)
		binary.BigEndian.PutUint32(offset, uint32(i*sizePerBlock))
		size := make([]byte, 4)
		binary.BigEndian.PutUint32(size, uint32(payloadSize))
		messagePayload := append(messageIndex, offset...)
		messagePayload = append(messagePayload, size...)

		message := types.NewPeerMessage(types.Request, messagePayload)
		if err := SendMessage(conn, message); err != nil {
			return nil, err
		}
	}

	// read all piece responses
	finalPayload := make([]byte, pieceSize)
	received := 0
	for received < len(payloadSizes) {
		msg, err := GetMessage(conn)
		if err != nil {
			return nil, err
		}
		if msg.ID != types.Piece {
			continue
		}
		idx := binary.BigEndian.Uint32(msg.Data[:4])
		begin := binary.BigEndian.Uint32(msg.Data[4:8])
		if idx != uint32(pieceIndex) {
			return nil, fmt.Errorf("unexpected piece index: got %d, expected %d", idx, pieceIndex)
		}
		block := msg.Data[8:]
		copy(finalPayload[begin:], block)
		received++
	}

	// verify integrity by comparing to piece hash
	dataHash := sha1.Sum(finalPayload)
	if dataHash != piece {
		return nil, fmt.Errorf("piece integrity check failed, got: %x, expected: %x", dataHash, piece)
	}

	return finalPayload, nil
}
