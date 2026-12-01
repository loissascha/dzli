package server

import (
	"bytes"
	"compress/bzip2"
	"context"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"net"
	"time"
)

const maxResponse = 1 << 20

// QueryMods retries complete A2S_RULES exchanges. Each attempt has a deadline,
// including challenges and fragment assembly; cancellation closes the socket.
func QueryMods(ctx context.Context, address string) ([]Mod, error) {
	var last error
	for attempt := 0; attempt < 3; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		data, err := queryRules(ctx, address, 4*time.Second)
		if err == nil {
			rules, err := parseRules(data)
			if err != nil {
				return nil, err
			}
			return DecodeMods(rules)
		}
		last = err
	}
	return nil, fmt.Errorf("query %s: %w; check the query port and UDP connectivity", address, last)
}

func queryRules(ctx context.Context, address string, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "udp", address)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return nil, err
	}
	request := []byte{255, 255, 255, 255, 0x56, 255, 255, 255, 255}
	for challenge := 0; challenge < 3; challenge++ {
		if _, err := conn.Write(request); err != nil {
			return nil, err
		}
		response, err := receive(conn)
		if err != nil {
			return nil, err
		}
		if len(response) == 5 && response[0] == 0x41 {
			copy(request[5:], response[1:])
			continue
		}
		if len(response) < 3 || response[0] != 0x45 {
			return nil, fmt.Errorf("unexpected A2S rules response")
		}
		return response[1:], nil
	}
	return nil, fmt.Errorf("too many A2S challenges")
}

// receive handles Source split packets, including compressed responses. All
// fragments must belong to one response; duplicates never advance completion.
func receive(conn net.Conn) ([]byte, error) {
	var id uint32
	var count int
	var parts [][]byte
	var size, checksum uint32
	totalBytes := 0
	for packets := 0; packets < 512; packets++ {
		buf := make([]byte, 65535)
		n, err := conn.Read(buf)
		if err != nil {
			return nil, err
		}
		buf = buf[:n]
		if n < 5 {
			return nil, fmt.Errorf("truncated A2S packet")
		}
		header := binary.LittleEndian.Uint32(buf)
		if header == 0xffffffff {
			if parts != nil {
				return nil, fmt.Errorf("mixed A2S packet types")
			}
			return buf[4:], nil
		}
		if header != 0xfffffffe || n < 12 {
			return nil, fmt.Errorf("invalid A2S split header")
		}
		packetID := binary.LittleEndian.Uint32(buf[4:])
		packetCount, index := int(buf[8]), int(buf[9])
		if packetCount == 0 || index >= packetCount {
			return nil, fmt.Errorf("invalid A2S fragment index")
		}
		if parts == nil {
			id, count = packetID, packetCount
			parts = make([][]byte, count)
		} else if id != packetID || count != packetCount {
			return nil, fmt.Errorf("inconsistent A2S fragments")
		}
		payload := buf[12:]
		if id&0x80000000 != 0 && index == 0 {
			if len(payload) < 8 {
				return nil, fmt.Errorf("truncated compressed A2S header")
			}
			size = binary.LittleEndian.Uint32(payload)
			checksum = binary.LittleEndian.Uint32(payload[4:])
			if size > maxResponse {
				return nil, fmt.Errorf("A2S response too large")
			}
			payload = payload[8:]
		}
		if parts[index] == nil {
			totalBytes += len(payload)
			if totalBytes > maxResponse {
				return nil, fmt.Errorf("A2S response too large")
			}
			parts[index] = append([]byte{}, payload...)
		}
		complete := true
		for _, part := range parts {
			if part == nil {
				complete = false
				break
			}
		}
		if !complete {
			continue
		}
		result := bytes.Join(parts, nil)
		if id&0x80000000 != 0 {
			result, err = io.ReadAll(io.LimitReader(bzip2.NewReader(bytes.NewReader(result)), maxResponse+1))
			if err != nil || len(result) > maxResponse || uint32(len(result)) != size || crc32.ChecksumIEEE(result) != checksum {
				return nil, fmt.Errorf("invalid compressed A2S response")
			}
		}
		// Some servers repeat the single-packet marker inside the split body.
		result = bytes.TrimPrefix(result, []byte{255, 255, 255, 255})
		return result, nil
	}
	return nil, fmt.Errorf("too many A2S fragments")
}

func parseRules(data []byte) (map[string][]byte, error) {
	if len(data) < 2 {
		return nil, io.ErrUnexpectedEOF
	}
	count := int(binary.LittleEndian.Uint16(data))
	data = data[2:]
	rules := make(map[string][]byte, count)
	for range count {
		key, rest, ok := bytes.Cut(data, []byte{0})
		if !ok {
			return nil, fmt.Errorf("truncated A2S rule key")
		}
		value, rest, ok := bytes.Cut(rest, []byte{0})
		if !ok {
			return nil, fmt.Errorf("truncated A2S rule value")
		}
		if _, exists := rules[string(key)]; exists {
			return nil, fmt.Errorf("duplicate A2S rule key")
		}
		rules[string(key)] = value
		data = rest
	}
	if len(data) != 0 {
		return nil, fmt.Errorf("unexpected trailing A2S rules data")
	}
	return rules, nil
}
