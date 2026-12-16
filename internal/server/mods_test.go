package server

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func modFixture(ids ...uint64) []byte {
	var b bytes.Buffer
	b.Write([]byte{2, 0, 0, 0, byte(len(ids))})
	for _, id := range ids {
		_ = binary.Write(&b, binary.LittleEndian, uint32(123))
		b.WriteByte(8)
		_ = binary.Write(&b, binary.LittleEndian, id)
		b.WriteByte(4)
		b.WriteString("Test")
	}
	b.WriteByte(0) // signatures
	return b.Bytes()
}

func encode(data []byte) []byte {
	var out []byte
	for _, b := range data {
		switch b {
		case 0:
			out = append(out, 1, 2)
		case 1:
			out = append(out, 1, 1)
		case 255:
			out = append(out, 1, 3)
		default:
			out = append(out, b)
		}
	}
	return out
}

func TestDecodeMods(t *testing.T) {
	const largeID = uint64(0xff01000012345678)
	encoded := encode(modFixture(largeID, 42, 42))
	// Split in the middle of an escape to verify joining precedes decoding.
	rules := map[string][]byte{"\x02\x01": encoded[3:], "\x01\x01": encoded[:3]}
	mods, err := DecodeMods(rules)
	if err != nil {
		t.Fatal(err)
	}
	if len(mods) != 2 || mods[0].ID != largeID || mods[1].ID != 42 {
		t.Fatalf("unexpected mods: %+v", mods)
	}
}

func TestDecodeModsMAGFlags(t *testing.T) {
	// Synthetic, reduced version of MAG's response with a signature record.
	data := modFixture(2615326826, 3516451222)
	data[1] = 0x08
	data[len(data)-1] = 1
	data = append(data, 3, 'k', 'e', 'y')
	decode := func(payload []byte) ([]Mod, error) {
		return DecodeMods(map[string][]byte{"\x01\x01": encode(payload)})
	}
	mods, err := decode(data)
	if err != nil || len(mods) != 2 || mods[0].ID != 2615326826 || mods[1].ID != 3516451222 {
		t.Fatalf("MAG flags: mods=%v, err=%v", mods, err)
	}
	if _, err := decode(data[:len(data)-1]); err == nil {
		t.Fatal("accepted truncated signature with MAG flags")
	}
	for _, flags := range []byte{0x02, 0x09, 0x0a, 0x80} {
		data[1] = flags
		if _, err := decode(data); err == nil {
			t.Fatalf("accepted unsupported flags 0x%02x", flags)
		}
	}
}

func TestDecodeModsRejectsIncomplete(t *testing.T) {
	valid := modFixture(42)
	for i := 0; i < len(valid); i++ {
		_, err := DecodeMods(map[string][]byte{"\x01\x01": encode(valid[:i])})
		if err == nil {
			t.Fatalf("accepted truncation at byte %d", i)
		}
	}
	for _, data := range [][]byte{nil, {1}, {1, 4}, encode([]byte{3, 0, 0, 0, 0, 0}), encode([]byte{2, 1, 0, 0, 0, 0}), encode(modFixture(0))} {
		if _, err := DecodeMods(map[string][]byte{"\x01\x01": data}); err == nil {
			t.Fatalf("accepted invalid payload %x", data)
		}
	}
	if _, err := DecodeMods(nil); err == nil {
		t.Fatal("missing metadata treated as vanilla")
	}
	mods, err := DecodeMods(map[string][]byte{"\x01\x01": encode(modFixture())})
	if err != nil || len(mods) != 0 {
		t.Fatalf("valid vanilla response: %v, %v", mods, err)
	}
}

func FuzzDecodeMods(f *testing.F) {
	f.Add(encode(modFixture(123)))
	f.Add([]byte{1})
	f.Fuzz(func(t *testing.T, data []byte) {
		_, _ = DecodeMods(map[string][]byte{"\x01\x01": data})
	})
}
