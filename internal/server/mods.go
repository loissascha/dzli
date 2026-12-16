package server

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
	"sort"
)

type Mod struct {
	ID   uint64
	Name string
}

// DecodeMods decodes DayZ's protocol-v2 binary rules extension. Missing or
// overflowed data is an error, never an empty (vanilla) mod list.
func DecodeMods(rules map[string][]byte) ([]Mod, error) {
	keys := make([]string, 0)
	for key := range rules {
		if len(key) == 2 {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return nil, fmt.Errorf("server did not provide DayZ mod metadata")
	}
	sort.Slice(keys, func(i, j int) bool {
		return binary.LittleEndian.Uint16([]byte(keys[i])) < binary.LittleEndian.Uint16([]byte(keys[j]))
	})
	var encoded []byte
	for _, key := range keys {
		encoded = append(encoded, rules[key]...)
	}
	var data []byte
	for i := 0; i < len(encoded); i++ {
		b := encoded[i]
		if b == 1 {
			i++
			if i == len(encoded) {
				return nil, fmt.Errorf("truncated DayZ escape sequence")
			}
			switch encoded[i] {
			case 1:
				b = 1
			case 2:
				b = 0
			case 3:
				b = 255
			default:
				return nil, fmt.Errorf("invalid DayZ escape sequence")
			}
		}
		data = append(data, b)
	}
	r := bytes.NewReader(data)
	version, err := r.ReadByte()
	if err != nil || version != 2 {
		return nil, fmt.Errorf("unsupported or missing DayZ rules version %d", version)
	}
	flags, err := r.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("missing DayZ metadata flags")
	}
	// MAG sends 0x08 with complete mod and signature records. Its meaning
	// is unconfirmed, so accept only that exact value in addition to zero.
	if flags != 0 && flags != 0x08 {
		return nil, fmt.Errorf("unsupported DayZ metadata flags 0x%02x (possible overflow)", flags)
	}
	var dlcFlags uint16
	if err := binary.Read(r, binary.LittleEndian, &dlcFlags); err != nil {
		return nil, fmt.Errorf("truncated DayZ DLC metadata")
	}
	for range bits.OnesCount16(dlcFlags) {
		var hash uint32
		if err := binary.Read(r, binary.LittleEndian, &hash); err != nil {
			return nil, err
		}
	}
	count, err := r.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("missing DayZ mod count")
	}
	mods := make([]Mod, 0, int(count))
	seen := make(map[uint64]bool)
	for range int(count) {
		var hash uint32
		if err := binary.Read(r, binary.LittleEndian, &hash); err != nil {
			return nil, fmt.Errorf("truncated DayZ mod hash")
		}
		length, err := r.ReadByte()
		if err != nil || length&15 == 0 || length&15 > 8 {
			return nil, fmt.Errorf("invalid Workshop ID length")
		}
		var idBytes [8]byte
		if _, err := io.ReadFull(r, idBytes[:length&15]); err != nil {
			return nil, fmt.Errorf("truncated Workshop ID")
		}
		id := binary.LittleEndian.Uint64(idBytes[:])
		if id == 0 {
			return nil, fmt.Errorf("server requires a non-Workshop mod; automatic preparation is unsupported")
		}
		name, err := readString(r)
		if err != nil {
			return nil, fmt.Errorf("truncated mod name")
		}
		if !seen[id] {
			mods = append(mods, Mod{id, CleanText(name)})
			seen[id] = true
		}
	}
	signatures, err := r.ReadByte()
	if err != nil {
		return nil, fmt.Errorf("missing DayZ signatures")
	}
	for range int(signatures) {
		if _, err := readString(r); err != nil {
			return nil, fmt.Errorf("truncated DayZ signature")
		}
	}
	return mods, nil
}

func readString(r *bytes.Reader) (string, error) {
	n, err := r.ReadByte()
	if err != nil {
		return "", err
	}
	b := make([]byte, n)
	_, err = io.ReadFull(r, b)
	return string(b), err
}
