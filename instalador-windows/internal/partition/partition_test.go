package partition

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"testing"
)

func TestAppendHybridKeepsEFIAndAddsThird(t *testing.T) {
	const isoSectors = 16384 // 8 MiB
	const diskSectors = 131072
	table := syntheticHybrid(isoSectors)
	boot := append([]byte(nil), table[:446]...)
	efiBefore := append([]byte(nil), table[2*Sector+128:2*Sector+128+48]...)

	res, err := Append(table, diskSectors, isoSectors*Sector)
	if err != nil {
		t.Fatal(err)
	}
	if res.Kind != "gpt" || res.Partition.Number != 3 {
		t.Fatalf("resultado %+v", res.Partition)
	}
	if res.Partition.StartLBA != isoSectors || res.Partition.StartLBA%Align != 0 {
		t.Fatalf("início %d", res.Partition.StartLBA)
	}
	if res.Partition.StartLBA < isoSectors {
		t.Fatal("a partição nova invade a ISO")
	}
	if res.Partition.Bytes() < MinPartitionBytes {
		t.Fatalf("partição curta: %d", res.Partition.Bytes())
	}
	wantEnd := uint64(diskSectors - 1 - 32 - 1)
	if res.Partition.EndLBA != wantEnd {
		t.Fatalf("fim %d want %d", res.Partition.EndLBA, wantEnd)
	}

	var mbr, header, ents []byte
	for _, p := range res.Patches {
		switch p.LBA {
		case 0:
			mbr = p.Data
		case 1:
			header = p.Data
		case 2:
			ents = p.Data
		}
	}
	if !bytes.Equal(mbr[:446], boot) {
		t.Fatal("o código de boot do MBR mudou")
	}
	if mbr[510] != 0x55 || mbr[511] != 0xAA {
		t.Fatal("assinatura do MBR sumiu")
	}
	if mbr[446+32+4] != 0x83 {
		t.Fatalf("MBR da 3ª entrada = %#x", mbr[446+32+4])
	}
	// Entrada EFI do MBR (segunda) permanece tipo EF.
	if mbr[446+16+4] != 0xEF {
		t.Fatal("partição EFI do MBR foi alterada")
	}
	if _, err := parseHeader(header); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ents[128:128+48], efiBefore) {
		t.Fatal("entrada EFI da GPT mudou")
	}
	linux := ents[256 : 256+128]
	if !bytes.Equal(linux[:16], LinuxGUID[:]) {
		t.Fatal("tipo da partição nova não é Linux")
	}
	gotStart := binary.LittleEndian.Uint64(linux[32:40])
	if gotStart != res.Partition.StartLBA {
		t.Fatalf("LBA %d", gotStart)
	}
	// A primeira entrada (dados da ISO) também fica intacta.
	if binary.LittleEndian.Uint64(ents[32:40]) != 4096 {
		t.Fatal("partição de dados da ISO mudou")
	}
}

func TestAppendRejectsTightDisk(t *testing.T) {
	const isoSectors = 16384
	table := syntheticHybrid(isoSectors)
	if _, err := Append(table, isoSectors+8000, isoSectors*Sector); err == nil {
		t.Fatal("disco sem espaço deveria falhar")
	}
}

func TestAppendMBROnly(t *testing.T) {
	mbr := make([]byte, Sector)
	for i := 0; i < 440; i++ {
		mbr[i] = 0xAB
	}
	mbr[510], mbr[511] = 0x55, 0xAA
	// Partição 1 cobre a ISO.
	binary.LittleEndian.PutUint32(mbr[446+8:], 0)
	binary.LittleEndian.PutUint32(mbr[446+12:], 2048)
	mbr[446+4] = 0x0C
	res, err := Append(mbr, 40960, 2048*Sector)
	if err != nil {
		t.Fatal(err)
	}
	if res.Kind != "mbr" || res.Partition.Number != 2 {
		t.Fatalf("%+v", res)
	}
	if res.Partition.StartLBA != Align || res.Patches[0].Data[446+16+4] != 0x83 {
		t.Fatalf("start %d type %#x", res.Partition.StartLBA, res.Patches[0].Data[446+16+4])
	}
	if !bytes.Equal(res.Patches[0].Data[:440], mbr[:440]) {
		t.Fatal("boot code alterado")
	}
}

func syntheticHybrid(isoSectors uint64) []byte {
	const entries = 128
	buf := make([]byte, 34*Sector)
	for i := 0; i < 440; i++ {
		buf[i] = byte(0x10 + i%7)
	}
	buf[510], buf[511] = 0x55, 0xAA
	// MBR 1: tipo 0, cobre a ISO (isohybrid). MBR 2: EFI.
	binary.LittleEndian.PutUint32(buf[446+8:], 0)
	binary.LittleEndian.PutUint32(buf[446+12:], uint32(isoSectors))
	buf[446] = 0x80
	binary.LittleEndian.PutUint32(buf[446+16+8:], 2048)
	binary.LittleEndian.PutUint32(buf[446+16+12:], 2048)
	buf[446+16+4] = 0xEF

	ents := make([]byte, entries*128)
	writeGPTEntry(ents[0:128], basicGUID, 4096, isoSectors-1, "ISO")
	writeGPTEntry(ents[128:256], efiGUID, 2048, 4095, "EFI")
	var disk [16]byte
	for i := range disk {
		disk[i] = byte(i + 1)
	}
	entCRC := crc32.ChecksumIEEE(ents)
	header := encodeHeader(gptHeader{
		size: 92, my: 1, alt: isoSectors - 1, first: 34, last: isoSectors - 34,
		diskGUID: disk, entryLBA: 2, count: entries, entSize: 128,
	}, entCRC)
	copy(buf[Sector:], header)
	copy(buf[2*Sector:], ents)
	return buf
}

var (
	efiGUID   = [16]byte{0x28, 0x73, 0x2A, 0xC1, 0x1F, 0xF8, 0xD2, 0x11, 0xBA, 0x4B, 0x00, 0xA0, 0xC9, 0x3E, 0xC9, 0x3B}
	basicGUID = [16]byte{0xA2, 0xA0, 0xD0, 0xEB, 0xE5, 0xB9, 0x33, 0x44, 0x87, 0xC0, 0x68, 0xB6, 0xB7, 0x26, 0x99, 0xC7}
)

func writeGPTEntry(dst []byte, kind [16]byte, start, end uint64, name string) {
	copy(dst[:16], kind[:])
	for i := 16; i < 32; i++ {
		dst[i] = byte(i)
	}
	binary.LittleEndian.PutUint64(dst[32:], start)
	binary.LittleEndian.PutUint64(dst[40:], end)
	putUTF16Name(dst[56:], name)
}
