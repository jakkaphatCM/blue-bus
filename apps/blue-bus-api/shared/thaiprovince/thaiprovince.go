// Package thaiprovince holds the 77 Thai provinces a station may belong to.
package thaiprovince

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed provinces.json
var raw []byte

var (
	names []string
	set   map[string]struct{}
)

func init() {
	if err := json.Unmarshal(raw, &names); err != nil {
		panic("thaiprovince: bad provinces.json: " + err.Error())
	}
	set = make(map[string]struct{}, len(names))
	for _, n := range names {
		set[n] = struct{}{}
	}
}

// Names returns a copy of the list, Bangkok first, then Royal Institute order.
func Names() []string {
	return append([]string(nil), names...)
}

// Valid reports whether name, trimmed, is exactly one of the provinces.
func Valid(name string) bool {
	_, ok := set[strings.TrimSpace(name)]
	return ok
}
