package server

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"net"
	"testing"
	"time"
)

func rulesFixture() []byte {
	data := []byte{0x45, 1, 0, 1, 1, 0}
	data = append(data, encode(modFixture(123456789))...)
	return append(data, 0)
}

func splitPacket(index byte, data []byte) []byte {
	header := []byte{254, 255, 255, 255, 4, 3, 2, 1, 2, index, 0, 5}
	return append(header, data...)
}

func TestQueryChallengeAndOutOfOrderSplit(t *testing.T) {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	errs := make(chan error, 1)
	go func() {
		_ = conn.SetDeadline(time.Now().Add(2 * time.Second))
		buf := make([]byte, 4096)
		n, addr, err := conn.ReadFrom(buf)
		if err != nil {
			errs <- err
			return
		}
		if !bytes.Equal(buf[:n], []byte{255, 255, 255, 255, 0x56, 255, 255, 255, 255}) {
			errs <- &fixtureError{"invalid initial query"}
			return
		}
		challenge := []byte{9, 8, 7, 6}
		_, err = conn.WriteTo(append([]byte{255, 255, 255, 255, 0x41}, challenge...), addr)
		if err != nil {
			errs <- err
			return
		}
		n, addr, err = conn.ReadFrom(buf)
		if err != nil {
			errs <- err
			return
		}
		if n != 9 || !bytes.Equal(buf[5:n], challenge) {
			errs <- &fixtureError{"challenge not echoed"}
			return
		}
		response := append([]byte{255, 255, 255, 255}, rulesFixture()...)
		mid := len(response) / 2
		for _, packet := range [][]byte{splitPacket(1, response[mid:]), splitPacket(1, response[mid:]), splitPacket(0, response[:mid])} {
			if _, err := conn.WriteTo(packet, addr); err != nil {
				errs <- err
				return
			}
		}
		errs <- nil
	}()
	mods, err := QueryMods(context.Background(), conn.LocalAddr().String())
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) != 1 || mods[0].ID != 123456789 {
		t.Fatalf("unexpected mods %+v", mods)
	}
	if err := <-errs; err != nil {
		t.Fatal(err)
	}
}

type fixtureError struct{ message string }

func (e *fixtureError) Error() string { return e.message }

func TestQueryCancellation(t *testing.T) {
	conn, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := QueryMods(ctx, conn.LocalAddr().String()); err == nil {
		t.Fatal("expected cancellation")
	}
	if time.Since(start) > time.Second {
		t.Fatal("cancellation did not interrupt UDP read")
	}
}

func TestParseRulesBinaryAndTruncation(t *testing.T) {
	data := rulesFixture()[1:]
	rules, err := parseRules(data)
	if err != nil || !bytes.Equal(rules["\x01\x01"], encode(modFixture(123456789))) {
		t.Fatalf("%v %v", rules, err)
	}
	for i := 0; i < len(data); i++ {
		if _, err := parseRules(data[:i]); err == nil {
			t.Fatalf("accepted truncated packet %d", i)
		}
	}
	duplicate := append([]byte{}, data...)
	binary.LittleEndian.PutUint16(duplicate, 2)
	duplicate = append(duplicate, data[2:]...)
	if _, err := parseRules(duplicate); err == nil {
		t.Fatal("accepted duplicate rule")
	}
}

func FuzzParseRules(f *testing.F) {
	f.Add(rulesFixture()[1:])
	f.Fuzz(func(t *testing.T, data []byte) { _, _ = parseRules(data) })
}

func TestCompressedSplitResponse(t *testing.T) {
	// bzip2-compressed single-packet marker followed by E + zero rules.
	compressed, err := hex.DecodeString("425a68393141592653598f6ec0a4000003c400c00002000000a0002198198171c85dc914e142423dbb0290")
	if err != nil {
		t.Fatal(err)
	}
	plain := []byte{255, 255, 255, 255, 0x45, 0, 0}
	for _, corrupt := range []bool{false, true} {
		a, b := net.Pipe()
		_ = a.SetDeadline(time.Now().Add(time.Second))
		header := []byte{254, 255, 255, 255, 1, 0, 0, 128, 1, 0, 0, 5}
		header = binary.LittleEndian.AppendUint32(header, uint32(len(plain)))
		crc := crc32.ChecksumIEEE(plain)
		if corrupt {
			crc++
		}
		header = binary.LittleEndian.AppendUint32(header, crc)
		go func() { defer b.Close(); _, _ = b.Write(append(header, compressed...)) }()
		got, err := receive(a)
		a.Close()
		if corrupt {
			if err == nil {
				t.Fatal("accepted corrupt CRC")
			}
		} else if err != nil || !bytes.Equal(got, plain[4:]) {
			t.Fatalf("%x %v", got, err)
		}
	}
}
