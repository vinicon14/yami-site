// JSON emitido pelo PowerShell (Win32_DiskDrive + disco do Windows).
package diskscript

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf16"

	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
)

type Raw struct {
	Index         int
	Model         string
	Serial        string
	Signature     string
	Rotation      string
	PhysicalBus   string
	Size          uint64
	InterfaceType string
	MediaType     string
	PNPDeviceID   string
	System        bool
	Boot          bool
	WindowsVolume bool
	Volumes       []diskfilter.Volume
	Partitions    []diskfilter.Partition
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
		System     json.RawMessage `json:"system"`
		Boot       json.RawMessage `json:"boot"`
		Windows    json.RawMessage `json:"windows"`
		Disks      json.RawMessage `json:"disks"`
		Volumes    json.RawMessage `json:"volumes"`
		Partitions json.RawMessage `json:"partitions"`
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
	windowsDisks, err := intSet(env.Windows)
	if err != nil {
		return nil, err
	}
	items, err := decodeDisks(env.Disks)
	if err != nil {
		return nil, err
	}
	volumes, err := decodeVolumes(env.Volumes)
	if err != nil {
		return nil, err
	}
	parts, err := decodeParts(env.Partitions)
	if err != nil {
		return nil, err
	}
	out := make([]Raw, 0, len(items))
	for _, item := range items {
		out = append(out, Raw{
			Index:         item.Index,
			Model:         item.Model,
			Serial:        item.SerialNumber,
			Signature:     item.Signature,
			Rotation:      item.Rotation,
			PhysicalBus:   item.PhysicalBus,
			Size:          item.size(),
			InterfaceType: item.InterfaceType,
			MediaType:     item.MediaType,
			PNPDeviceID:   item.PNPDeviceID,
			System:        system[item.Index],
			Boot:          boot[item.Index],
			WindowsVolume: windowsDisks[item.Index],
			Volumes:       volumes[item.Index],
			Partitions:    parts[item.Index],
		})
	}
	return out, nil
}

func Facts(list []Raw) []diskfilter.Facts {
	out := make([]diskfilter.Facts, 0, len(list))
	for _, raw := range list {
		f := diskfilter.Classify(raw.Model, raw.InterfaceType, raw.MediaType, raw.PNPDeviceID, raw.System, raw.Boot)
		f.Number = raw.Index
		f.Serial = raw.Serial
		f.Signature = raw.Signature
		f.Rotation = strings.ToLower(strings.TrimSpace(raw.Rotation))
		f.PhysicalBus = diskfilter.NormalizeBus(raw.PhysicalBus)
		f.SizeBytes = raw.Size
		f.WindowsVolume = raw.WindowsVolume
		f.Volumes = raw.Volumes
		f.Partitions = raw.Partitions
		out = append(out, f)
	}
	return out
}

type diskJSON struct {
	Index         int     `json:"Index"`
	Model         string  `json:"Model"`
	SerialNumber  string  `json:"SerialNumber"`
	Signature     string  `json:"Signature"`
	Rotation      string  `json:"Rotation"`
	PhysicalBus   string  `json:"PhysicalBus"`
	Size          float64 `json:"Size"`
	InterfaceType string  `json:"InterfaceType"`
	MediaType     string  `json:"MediaType"`
	PNPDeviceID   string  `json:"PNPDeviceID"`
}

func decodeVolumes(raw json.RawMessage) (map[int][]diskfilter.Volume, error) {
	out := map[int][]diskfilter.Volume{}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return out, nil
	}
	var items []struct {
		Disk       int     `json:"Disk"`
		Letter     string  `json:"Letter"`
		Label      string  `json:"Label"`
		FileSystem string  `json:"FileSystem"`
		Size       float64 `json:"Size"`
		Free       float64 `json:"Free"`
	}
	if raw[0] == '{' {
		raw = append([]byte{'['}, append(raw, ']')...)
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	for _, item := range items {
		out[item.Disk] = append(out[item.Disk], diskfilter.Volume{
			Letter: item.Letter, Label: item.Label, FileSystem: item.FileSystem,
			Size: u64(item.Size), Free: u64(item.Free),
		})
	}
	return out, nil
}

func decodeParts(raw json.RawMessage) (map[int][]diskfilter.Partition, error) {
	out := map[int][]diskfilter.Partition{}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || string(raw) == "null" {
		return out, nil
	}
	var items []struct {
		Disk  int     `json:"Disk"`
		Index int     `json:"Index"`
		Type  string  `json:"Type"`
		Size  float64 `json:"Size"`
		Boot  bool    `json:"Boot"`
	}
	if raw[0] == '{' {
		raw = append([]byte{'['}, append(raw, ']')...)
	}
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, err
	}
	for _, item := range items {
		out[item.Disk] = append(out[item.Disk], diskfilter.Partition{
			Index: item.Index, Type: item.Type, Size: u64(item.Size), Boot: item.Boot,
		})
	}
	return out, nil
}

func u64(n float64) uint64 {
	if n <= 0 {
		return 0
	}
	return uint64(n)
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
