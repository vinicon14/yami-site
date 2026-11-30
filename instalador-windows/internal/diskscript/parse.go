// JSON emitido pelo PowerShell (Win32_DiskDrive + disco do Windows).
package diskscript

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"unicode/utf16"

	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
)

type Raw struct {
	Index         int
	Model         string
	Size          uint64
	InterfaceType string
	MediaType     string
	PNPDeviceID   string
	System        bool
	Boot          bool
}

func DecodeOutput(b []byte) string {
	if len(b) >= 2 && b[0] == 0xFF && b[1] == 0xFE {
		if len(b)%2 != 0 {
			b = b[:len(b)-1]
		}
		u := make([]uint16, 0, len(b)/2-1)
		for i := 2; i+1 < len(b); i += 2 {
			u = append(u, binary.LittleEndian.Uint16(b[i:i+2]))
		}
		return string(utf16.Decode(u))
	}
	return string(bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF}))
}

func Parse(data []byte) ([]Raw, error) {
	text := stringsTrim(DecodeOutput(data))
	if text == "" {
		return nil, fmt.Errorf("resposta vazia do Windows")
	}
	var env struct {
		System json.RawMessage `json:"system"`
		Boot   json.RawMessage `json:"boot"`
		Disks  json.RawMessage `json:"disks"`
	}
	if err := json.Unmarshal([]byte(text), &env); err != nil {
		return nil, fmt.Errorf("JSON dos discos: %w", err)
	}
	system, err := intSet(env.System)
	if err != nil {
		return nil, err
	}
	boot, err := intSet(env.Boot)
	if err != nil {
		return nil, err
	}
	items, err := decodeDisks(env.Disks)
	if err != nil {
		return nil, err
	}
	out := make([]Raw, 0, len(items))
	for _, item := range items {
		out = append(out, Raw{
			Index:         item.Index,
			Model:         item.Model,
			Size:          item.size(),
			InterfaceType: item.InterfaceType,
			MediaType:     item.MediaType,
			PNPDeviceID:   item.PNPDeviceID,
			System:        system[item.Index],
			Boot:          boot[item.Index],
		})
	}
	return out, nil
}

func Facts(list []Raw) []diskfilter.Facts {
	out := make([]diskfilter.Facts, 0, len(list))
	for _, raw := range list {
		f := diskfilter.Classify(raw.Model, raw.InterfaceType, raw.MediaType, raw.PNPDeviceID, raw.System, raw.Boot)
		f.Number = raw.Index
		f.SizeBytes = raw.Size
		out = append(out, f)
	}
	return out
}

type diskJSON struct {
	Index         int     `json:"Index"`
	Model         string  `json:"Model"`
	Size          float64 `json:"Size"`
	InterfaceType string  `json:"InterfaceType"`
	MediaType     string  `json:"MediaType"`
	PNPDeviceID   string  `json:"PNPDeviceID"`
}

func (d diskJSON) size() uint64 {
	if d.Size <= 0 {
		return 0
	}
	return uint64(d.Size)
}

func decodeDisks(raw json.RawMessage) ([]diskJSON, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return nil, fmt.Errorf("nenhum disco na resposta")
	}
	if raw[0] == '{' {
		var one diskJSON
		if err := json.Unmarshal(raw, &one); err != nil {
			return nil, err
		}
		return []diskJSON{one}, nil
	}
	var many []diskJSON
	if err := json.Unmarshal(raw, &many); err != nil {
		return nil, err
	}
	return many, nil
}

func intSet(raw json.RawMessage) (map[int]bool, error) {
	set := map[int]bool{}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return set, nil
	}
	var nums []int
	if raw[0] == '[' {
		if err := json.Unmarshal(raw, &nums); err != nil {
			return nil, err
		}
	} else {
		var n int
		if err := json.Unmarshal(raw, &n); err != nil {
			return nil, err
		}
		nums = []int{n}
	}
	for _, n := range nums {
		if n >= 0 {
			set[n] = true
		}
	}
	return set, nil
}

func stringsTrim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\r' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
