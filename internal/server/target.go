// Package server queries DayZ servers directly, without directory APIs.
package server

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"unicode"
)

type Target struct {
	Address   string `json:"address"`
	QueryPort uint16 `json:"query_port"`
}

func NewTarget(address string, queryPort int) (Target, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil || host == "" {
		return Target{}, fmt.Errorf("expected host:game-port (IPv6: [address]:port)")
	}
	if strings.ContainsAny(host, `/\;"`) || strings.ContainsFunc(host, unicode.IsSpace) || strings.ContainsFunc(host, unicode.IsControl) {
		return Target{}, fmt.Errorf("invalid server host")
	}
	p, err := strconv.Atoi(port)
	if err != nil || p < 1 || p > 65535 {
		return Target{}, fmt.Errorf("game port must be between 1 and 65535")
	}
	if queryPort < 1 || queryPort > 65535 {
		return Target{}, fmt.Errorf("--query-port is required and must be between 1 and 65535")
	}
	return Target{net.JoinHostPort(strings.ToLower(host), strconv.Itoa(p)), uint16(queryPort)}, nil
}

func (t Target) QueryAddress() string {
	host, _, _ := net.SplitHostPort(t.Address)
	return net.JoinHostPort(host, strconv.Itoa(int(t.QueryPort)))
}

// CleanText prevents server-supplied names from injecting terminal control sequences.
func CleanText(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.ToValidUTF8(s, "�"))
}
