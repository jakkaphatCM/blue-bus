// Package thaiprovince holds the 77 Thai provinces a station may belong to.
package thaiprovince

import (
	_ "embed"
	"encoding/json"
	"strings"
)

//go:embed provinces.json
var raw []byte

//go:embed provinces_en.json
var rawEn []byte

var (
	names []string
	set   map[string]struct{}
	en    map[string]string
)

func init() {
	if err := json.Unmarshal(raw, &names); err != nil {
		panic("thaiprovince: bad provinces.json: " + err.Error())
	}
	var namesEn []string
	if err := json.Unmarshal(rawEn, &namesEn); err != nil {
		panic("thaiprovince: bad provinces_en.json: " + err.Error())
	}
	if len(namesEn) != len(names) {
		panic("thaiprovince: provinces_en.json must list the same provinces as provinces.json")
	}
	set = make(map[string]struct{}, len(names))
	en = make(map[string]string, len(names))
	for i, n := range names {
		set[n] = struct{}{}
		en[n] = namesEn[i]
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

// English returns the English name of a province given its Thai name,
// trimmed; false when it is not one of the 77.
func English(th string) (string, bool) {
	e, ok := en[strings.TrimSpace(th)]
	return e, ok
}
