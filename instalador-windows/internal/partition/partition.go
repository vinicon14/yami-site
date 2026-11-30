// Acrescenta a partição de persistência depois da ISO, no mesmo espírito de
// `sfdisk --append`: não mexe na partição EFI nem no código de boot do MBR.
package partition

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"unicode/utf16"
)

const (
	Sector = 512
	// Align é 1 MiB, o padrão do sfdisk.
	Align             = 2048
	MinPartitionBytes = 8 << 20
)

// Linux filesystem 0FC63DAF-8483-4772-8E79-3D69D8477DE4
var LinuxGUID = [16]byte{0xAF, 0x3D, 0xC6, 0x0F, 0x83, 0x84, 0x72, 0x47, 0x8E, 0x79, 0x3D, 0x69, 0xD8, 0x47, 0x7D, 0xE4}

type Patch struct {
	LBA  uint64
	Data []byte
}

type Partition struct {
	Number   int
	StartLBA uint64
	EndLBA   uint64
	Name     string
}

func (p Partition) Bytes() int64 {
	return int64(p.EndLBA-p.StartLBA+1) * Sector
}

func (p Partition) Offset() int64 {
	return int64(p.StartLBA) * Sector
}

type Result struct {
	Kind      string
	Partition Partition
	Patches   []Patch
}

// Append lê a tabela no começo da ISO (MBR e, se houver, GPT) e devolve os
// setores que devem ser regravados no disco já do tamanho final.
func Append(table []byte, diskSectors uint64, isoBytes int64) (Result, error) {
	if isoBytes <= 0 {
		return Result{}, fmt.Errorf("tamanho da ISO inválido")
	}
	if diskSectors < 64 || uint64(len(table)) < Sector {
		return Result{}, fmt.Errorf("tabela de partição incompleta")
	}
	if table[510] != 0x55 || table[511] != 0xAA {
		return Result{}, fmt.Errorf("o MBR da ISO não tem a assinatura 55 AA")
	}
	if isGPT(table) {
		return appendGPT(table, diskSectors, isoBytes)
	}
	return appendMBR(table, diskSectors, isoBytes)
}

func isGPT(table []byte) bool {
	return len(table) >= 2*Sector && string(table[Sector:Sector+8]) == "EFI PART"
}

type gptHeader struct {
	size     uint32
	my       uint64
	alt      uint64
	first    uint64
	last     uint64
	diskGUID [16]byte
	entryLBA uint64
	count    uint32
	entSize  uint32
}

func appendGPT(table []byte, diskSectors uint64, isoBytes int64) (Result, error) {
	h, err := parseHeader(table[Sector:])
	if err != nil {
		return Result{}, err
	}
	if h.my != 1 {
		return Result{}, fmt.Errorf("GPT primário fora do LBA 1")
	}
	if h.entSize < 128 || h.count == 0 || h.count > 256 {
		return Result{}, fmt.Errorf("tabela GPT com tamanho inesperado")
	}
	entBytes := int(h.count * h.entSize)
	entSectors := (uint64(entBytes) + Sector - 1) / Sector
	need := (h.entryLBA + entSectors) * Sector
	if uint64(len(table)) < need {
		return Result{}, fmt.Errorf("a ISO não trouxe as entradas GPT")
	}
	ents := append([]byte(nil), table[h.entryLBA*Sector:h.entryLBA*Sector+uint64(entBytes)]...)
	if crc32.ChecksumIEEE(ents) != binary.LittleEndian.Uint32(table[Sector+88:Sector+92]) {
		return Result{}, fmt.Errorf("CRC das entradas GPT não confere")
	}
	var ranges []interval
	slot := -1
	for i := 0; i < int(h.count); i++ {
		e := ents[i*int(h.entSize) : (i+1)*int(h.entSize)]
		if guidZero(e[:16]) {
			if slot < 0 {
				slot = i
			}
			continue
		}
		start := binary.LittleEndian.Uint64(e[32:40])
		end := binary.LittleEndian.Uint64(e[40:48])
		if end < start {
			return Result{}, fmt.Errorf("partição GPT %d inválida", i+1)
		}
		ranges = append(ranges, interval{start, end})
	}
	ranges = append(ranges, mbrRanges(table[:Sector])...)
	if slot < 0 {
		return Result{}, fmt.Errorf("não há entrada livre na GPT")
	}
	start, end, err := place(diskSectors, isoBytes, ranges, h.first, entSectors)
	if err != nil {
		return Result{}, err
	}
	e := ents[slot*int(h.entSize) : (slot+1)*int(h.entSize)]
	for i := range e {
		e[i] = 0
	}
	copy(e[:16], LinuxGUID[:])
	if _, err := rand.Read(e[16:32]); err != nil {
		return Result{}, err
	}
	binary.LittleEndian.PutUint64(e[32:40], start)
	binary.LittleEndian.PutUint64(e[40:48], end)
	putUTF16Name(e[56:128], "persistence")

	backupLBA := diskSectors - 1
	backupEntLBA := backupLBA - entSectors
	lastUsable := backupEntLBA - 1
	if end != lastUsable {
		return Result{}, fmt.Errorf("fim da partição inconsistente")
	}
	entCRC := crc32.ChecksumIEEE(ents)
	primary := encodeHeader(gptHeader{
		size: 92, my: 1, alt: backupLBA, first: h.first, last: lastUsable,
		diskGUID: h.diskGUID, entryLBA: h.entryLBA, count: h.count, entSize: h.entSize,
	}, entCRC)
	backup := encodeHeader(gptHeader{
		size: 92, my: backupLBA, alt: 1, first: h.first, last: lastUsable,
		diskGUID: h.diskGUID, entryLBA: backupEntLBA, count: h.count, entSize: h.entSize,
	}, entCRC)

	mbr := append([]byte(nil), table[:Sector]...)
	updateMBR(mbr, diskSectors, start, end, hybridMBR(table[:Sector]))

	entPad := make([]byte, entSectors*Sector)
	copy(entPad, ents)
	return Result{
		Kind: "gpt",
		Partition: Partition{
			Number:   slot + 1,
			StartLBA: start,
			EndLBA:   end,
			Name:     "persistence",
		},
		Patches: []Patch{
			{LBA: 0, Data: mbr},
			{LBA: 1, Data: padSector(primary)},
			{LBA: h.entryLBA, Data: entPad},
			{LBA: backupEntLBA, Data: append([]byte(nil), entPad...)},
			{LBA: backupLBA, Data: padSector(backup)},
		},
	}, nil
}

func appendMBR(table []byte, diskSectors uint64, isoBytes int64) (Result, error) {
	mbr := append([]byte(nil), table[:Sector]...)
	var ranges []interval
	slot := -1
	for i := 0; i < 4; i++ {
		e := mbr[446+i*16 : 446+(i+1)*16]
		if allZero(e) {
			if slot < 0 {
				slot = i
			}
			continue
		}
		typ := e[4]
		start := uint64(binary.LittleEndian.Uint32(e[8:12]))
		size := uint64(binary.LittleEndian.Uint32(e[12:16]))
		if typ == 0xEE || size == 0 {
			continue
		}
		ranges = append(ranges, interval{start, start + size - 1})
	}
	if slot < 0 {
		return Result{}, fmt.Errorf("não há entrada livre no MBR")
	}
	start, end, err := place(diskSectors, isoBytes, ranges, 1, 0)
	if err != nil {
		return Result{}, err
	}
	// Sem GPT o disco inteiro é utilizável até o último setor.
	end = diskSectors - 1
	if start > end || (end-start+1)*Sector < MinPartitionBytes {
		return Result{}, fmt.Errorf("não há espaço livre depois da ISO")
	}
	if start > 0xFFFFFFFF || end > 0xFFFFFFFF {
		return Result{}, fmt.Errorf("disco grande demais para MBR")
	}
	writeMBREntry(mbr[446+slot*16:446+(slot+1)*16], start, end)
	return Result{
		Kind: "mbr",
		Partition: Partition{
			Number:   slot + 1,
			StartLBA: start,
			EndLBA:   end,
			Name:     "persistence",
		},
		Patches: []Patch{{LBA: 0, Data: mbr}},
	}, nil
}

type interval struct{ start, end uint64 }

func place(diskSectors uint64, isoBytes int64, occupied []interval, firstUsable, entSectors uint64) (uint64, uint64, error) {
	isoSectors := uint64((isoBytes + Sector - 1) / Sector)
	minStart := isoSectors
	for _, r := range occupied {
		if r.end+1 > minStart {
			minStart = r.end + 1
		}
	}
	if firstUsable > minStart {
		minStart = firstUsable
	}
	start := alignUp(minStart, Align)
	var last uint64
	if entSectors > 0 {
		if diskSectors < entSectors+2 {
			return 0, 0, fmt.Errorf("disco pequeno demais para a GPT")
		}
		last = diskSectors - 1 - entSectors - 1
	} else {
		last = diskSectors - 1
	}
	if start > last || (last-start+1)*Sector < MinPartitionBytes {
		return 0, 0, fmt.Errorf("não há espaço livre depois da ISO para a persistência")
	}
	for _, r := range occupied {
		if start <= r.end && last >= r.start {
			return 0, 0, fmt.Errorf("a partição nova cruzaria uma partição da ISO")
		}
	}
	return start, last, nil
}

func alignUp(v, a uint64) uint64 {
	if a == 0 || v%a == 0 {
		return v
	}
	return v + (a - v%a)
}

func parseHeader(b []byte) (gptHeader, error) {
	if len(b) < 92 || string(b[:8]) != "EFI PART" {
		return gptHeader{}, fmt.Errorf("cabeçalho GPT ausente")
	}
	size := binary.LittleEndian.Uint32(b[12:16])
	if size < 92 || int(size) > len(b) {
		return gptHeader{}, fmt.Errorf("cabeçalho GPT curto")
	}
	tmp := append([]byte(nil), b[:size]...)
	want := binary.LittleEndian.Uint32(tmp[16:20])
	binary.LittleEndian.PutUint32(tmp[16:20], 0)
	if crc32.ChecksumIEEE(tmp) != want {
		return gptHeader{}, fmt.Errorf("CRC do cabeçalho GPT não confere")
	}
	h := gptHeader{
		size:     size,
		my:       binary.LittleEndian.Uint64(b[24:32]),
		alt:      binary.LittleEndian.Uint64(b[32:40]),
		first:    binary.LittleEndian.Uint64(b[40:48]),
		last:     binary.LittleEndian.Uint64(b[48:56]),
		entryLBA: binary.LittleEndian.Uint64(b[72:80]),
		count:    binary.LittleEndian.Uint32(b[80:84]),
		entSize:  binary.LittleEndian.Uint32(b[84:88]),
	}
	copy(h.diskGUID[:], b[56:72])
	return h, nil
}

func encodeHeader(h gptHeader, entCRC uint32) []byte {
	b := make([]byte, 92)
	copy(b[:8], "EFI PART")
	binary.LittleEndian.PutUint32(b[8:12], 0x00010000)
	binary.LittleEndian.PutUint32(b[12:16], 92)
	binary.LittleEndian.PutUint64(b[24:32], h.my)
	binary.LittleEndian.PutUint64(b[32:40], h.alt)
	binary.LittleEndian.PutUint64(b[40:48], h.first)
	binary.LittleEndian.PutUint64(b[48:56], h.last)
	copy(b[56:72], h.diskGUID[:])
	binary.LittleEndian.PutUint64(b[72:80], h.entryLBA)
	binary.LittleEndian.PutUint32(b[80:84], h.count)
	binary.LittleEndian.PutUint32(b[84:88], h.entSize)
	binary.LittleEndian.PutUint32(b[88:92], entCRC)
	binary.LittleEndian.PutUint32(b[16:20], crc32.ChecksumIEEE(b))
	return b
}

func padSector(b []byte) []byte {
	out := make([]byte, Sector)
	copy(out, b)
	return out
}

func guidZero(b []byte) bool {
	for _, c := range b {
		if c != 0 {
			return false
		}
	}
	return true
}

func allZero(b []byte) bool { return guidZero(b) }

func putUTF16Name(dst []byte, name string) {
	u := utf16.Encode([]rune(name))
	for i, c := range u {
		if i >= 36 {
			break
		}
		binary.LittleEndian.PutUint16(dst[i*2:], c)
	}
}

func mbrRanges(mbr []byte) []interval {
	var out []interval
	for i := 0; i < 4; i++ {
		e := mbr[446+i*16 : 446+(i+1)*16]
		if allZero(e) || e[4] == 0xEE {
			continue
		}
		start := uint64(binary.LittleEndian.Uint32(e[8:12]))
		size := uint64(binary.LittleEndian.Uint32(e[12:16]))
		if size == 0 {
			continue
		}
		out = append(out, interval{start, start + size - 1})
	}
	return out
}

func hybridMBR(mbr []byte) bool {
	for i := 0; i < 4; i++ {
		e := mbr[446+i*16 : 446+(i+1)*16]
		if allZero(e) {
			continue
		}
		if e[4] != 0xEE {
			return true
		}
	}
	return false
}

func updateMBR(mbr []byte, diskSectors, start, end uint64, hybrid bool) {
	added := false
	for i := 0; i < 4; i++ {
		e := mbr[446+i*16 : 446+(i+1)*16]
		if allZero(e) {
			if hybrid && !added && start <= 0xFFFFFFFF && end <= 0xFFFFFFFF {
				writeMBREntry(e, start, end)
				added = true
			}
			continue
		}
		if e[4] == 0xEE {
			binary.LittleEndian.PutUint32(e[8:12], 1)
			size := diskSectors - 1
			if size > 0xFFFFFFFF {
				size = 0xFFFFFFFF
			}
			binary.LittleEndian.PutUint32(e[12:16], uint32(size))
		}
	}
}

func writeMBREntry(e []byte, start, end uint64) {
	for i := range e {
		e[i] = 0
	}
	putCHS(e[1:4], start)
	e[4] = 0x83
	putCHS(e[5:8], end)
	binary.LittleEndian.PutUint32(e[8:12], uint32(start))
	binary.LittleEndian.PutUint32(e[12:16], uint32(end-start+1))
}

func putCHS(dst []byte, lba uint64) {
	const maxLBA = 1024 * 255 * 63
	if lba >= maxLBA {
		dst[0], dst[1], dst[2] = 0xFE, 0xFF, 0xFF
		return
	}
	cyl := lba / (255 * 63)
	head := (lba / 63) % 255
	sec := (lba % 63) + 1
	dst[0] = byte(head)
	dst[1] = byte(sec&0x3F) | byte((cyl>>8)&0x3)<<6
	dst[2] = byte(cyl)
}
