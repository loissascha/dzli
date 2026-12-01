package server

import (
	"bytes"
	"context"
	"net"
	"testing"
	"time"
)

func infoFixture() []byte {
	data := append([]byte{0x49, 17}, []byte("Server\x00Map\x00dayz\x00DayZ\x00")...)
	data = append(data, 0, 0, 42, 60, 0, 'd', 'l', 0, 1)
	return append(data, []byte("1.0\x00")...)
}

func TestParseInfo(t *testing.T) {
	data := infoFixture()
	info, err := parseInfo(data)
	if err != nil || info.Players != 42 || info.MaxPlayers != 60 {
		t.Fatalf("got %+v, %v", info, err)
	}
	for i := range len(data) {
		if _, err := parseInfo(data[:i]); err == nil {
			t.Fatalf("accepted truncation at %d", i)
		}
	}
	data[0] = 0x45
	if _, err := parseInfo(data); err == nil {
		t.Fatal("accepted rules response")
	}
}

func TestQueryInfoChallengeAndSplit(t *testing.T) {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	errs := make(chan error, 1)
	go func() {
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 4096)
		base := append([]byte{255, 255, 255, 255, 0x54}, []byte("Source Engine Query\x00")...)
		for i := 0; i < 3; i++ {
			n, addr, err := conn.ReadFrom(buf)
			if err != nil {
				errs <- err
				return
			}
			expected := append([]byte{}, base...)
			if i > 0 {
				expected = append(expected, byte(i), 2, 3, 4)
			}
			if !bytes.Equal(buf[:n], expected) {
				errs <- &fixtureError{"incorrect INFO request or challenge"}
				return
			}
			if i < 2 {
				_, err = conn.WriteTo([]byte{255, 255, 255, 255, 0x41, byte(i + 1), 2, 3, 4}, addr)
			} else {
				data := infoFixture()
				for _, packet := range [][]byte{splitPacket(1, data[10:]), splitPacket(0, data[:10])} {
					if _, err = conn.WriteTo(packet, addr); err != nil {
						break
					}
				}
			}
			if err != nil {
				errs <- err
				return
			}
		}
		errs <- nil
	}()
	info, err := QueryInfo(context.Background(), conn.LocalAddr().String())
	if err != nil || info.Players != 42 || info.MaxPlayers != 60 {
		t.Fatalf("got %+v, %v", info, err)
	}
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
}

func TestQueryInfoCancellationAndDeadline(t *testing.T) {
	for _, cancelOnRead := range []bool{false, true} {
		t.Run(map[bool]string{false: "deadline", true: "cancellation"}[cancelOnRead], func(t *testing.T) {
			conn, err := net.ListenPacket("udp", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
			defer cancel()
			done := make(chan struct{})
			go func() {
				defer close(done)
				_ = conn.SetReadDeadline(time.Now().Add(time.Second))
				_, _, _ = conn.ReadFrom(make([]byte, 1024))
				if cancelOnRead {
					cancel()
				}
			}()
			start := time.Now()
			if _, err := QueryInfo(ctx, conn.LocalAddr().String()); err == nil {
				t.Fatal("silent server succeeded")
			}
			if time.Since(start) > time.Second {
				t.Fatal("did not honor cancellation/deadline")
			}
			<-done
		})
	}
}
