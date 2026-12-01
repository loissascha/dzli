package server

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"time"
)

// Info contains server-reported player counts, not independently verified counts.
type Info struct {
	Players    int
	MaxPlayers int
}

// QueryInfo queries only the supplied query endpoint, with a single overall
// deadline covering DNS, challenges, and fragment assembly.
func QueryInfo(ctx context.Context, address string) (Info, error) {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(ctx, "udp", address)
	if err != nil {
		return Info{}, err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return Info{}, err
	}
	base := append([]byte{255, 255, 255, 255, 0x54}, []byte("Source Engine Query\x00")...)
	request := base
	for attempt := 0; attempt < 3; attempt++ {
		if _, err := conn.Write(request); err != nil {
			return Info{}, err
		}
		response, err := receive(conn)
		if err != nil {
			return Info{}, err
		}
		if len(response) == 5 && response[0] == 0x41 {
			request = append(append([]byte{}, base...), response[1:]...)
			continue
		}
		return parseInfo(response)
	}
	return Info{}, fmt.Errorf("too many A2S info challenges")
}

func parseInfo(data []byte) (Info, error) {
	if len(data) < 2 || data[0] != 0x49 {
		return Info{}, fmt.Errorf("unexpected A2S info response")
	}
	data = data[2:] // response type and protocol
	for range 4 {   // name, map, folder, game
		_, rest, ok := bytes.Cut(data, []byte{0})
		if !ok {
			return Info{}, io.ErrUnexpectedEOF
		}
		data = rest
	}
	// App ID, players, capacity, bots, server type, environment, visibility, VAC.
	if len(data) < 9 {
		return Info{}, io.ErrUnexpectedEOF
	}
	info := Info{Players: int(data[2]), MaxPlayers: int(data[3])}
	if !bytes.Contains(data[9:], []byte{0}) { // version string
		return Info{}, io.ErrUnexpectedEOF
	}
	// Optional EDF fields are not needed for player counts.
	return info, nil
}
