package diskfilter

import (
	"strings"
	"testing"
	"time"
)

func sampleHD() Facts {
	return Facts{
		Number: 2, Model: "WD Elements", Serial: "WD-WCAV123",
		SizeBytes: 466 << 30, Bus: "usb", External: true,
		Volumes: []Volume{{
			Letter: "E:", Label: "Arquivos", FileSystem: "NTFS",
			Size: 466 << 30, Free: 100 << 30,
		}},
		Partitions: []Partition{{Index: 0, Type: "GPT: Basic Data", Size: 466 << 30}},
	}
}

func TestDescribeEraseListsWhatWillGo(t *testing.T) {
	text := DescribeErase(sampleHD())
	for _, part := range []string{"E:", "Arquivos", "em uso", "Partição 0"} {
		if !strings.Contains(text, part) {
			t.Fatalf("aviso sem %q:\n%s", part, text)
		}
	}
	if !strings.Contains(text, FormatBytes((466-100)<<30)) {
		t.Fatalf("aviso sem o espaço usado:\n%s", text)
	}
	empty := DescribeErase(Facts{Number: 1, SizeBytes: 16 << 30})
	if !strings.Contains(empty, "ainda apaga") {
		t.Fatal(empty)
	}
}

func TestAllowWriteRefusesSwapAndMissingExtra(t *testing.T) {
	live := sampleHD()
	sel := Selection{Number: 2, Model: live.Model, Serial: "wd wcav-123", SizeBytes: live.SizeBytes}
	if err := AllowWrite(live, sel, live.SizeBytes); err != nil {
		t.Fatal(err)
	}
	if err := Authorize(live, sel, live.SizeBytes, false); err == nil {
		t.Fatal("extraConfirmed no arquivo não autoriza; falta a frase neste processo")
	}
	if err := Authorize(live, sel, live.SizeBytes, true); err != nil {
		t.Fatal(err)
	}
	swapped := live
	swapped.Serial = "OTHER"
	if err := AllowWrite(swapped, sel, swapped.SizeBytes); err == nil {
		t.Fatal("série diferente tem de recusar")
	}
	grown := live
	grown.SizeBytes = 32 << 30
	if err := AllowWrite(grown, sel, grown.SizeBytes); err == nil {
		t.Fatal("tamanho diferente tem de recusar")
	}
	sys := live
	sys.System = true
	if err := AllowWrite(sys, sel, sys.SizeBytes); err == nil {
		t.Fatal("disco do sistema tem de recusar mesmo com confirmação")
	}
	page := live
	page.WindowsVolume = true
	page.External = true
	if err := AllowWrite(page, sel, page.SizeBytes); err == nil {
		t.Fatal("volume do Windows tem de recusar")
	}
}

func TestAllowWriteFlashAndIoctl(t *testing.T) {
	live := Facts{
		Number: 1, Model: "Cruzer", Serial: "AA11",
		SizeBytes: 16 << 30, Bus: "usb", Removable: true,
	}
	sel := Selection{Number: 1, Model: "cruzer", Serial: "aa-11", SizeBytes: live.SizeBytes}
	if err := AllowWrite(live, sel, 0); err != nil {
		t.Fatal(err)
	}
	if err := AllowWrite(live, sel, live.SizeBytes+(1<<20)); err != nil {
		t.Fatal(err)
	}
	if err := AllowWrite(live, sel, 466<<30); err == nil {
		t.Fatal("tamanho do dispositivo diferente tem de recusar")
	}
	live.Serial = ""
	sel.Serial = "AA11"
	if err := AllowWrite(live, sel, live.SizeBytes); err == nil {
		t.Fatal("série que sumiu tem de recusar")
	}
}

func TestAllowWriteRefusesInternalDisk(t *testing.T) {
	for _, bus := range []string{"nvme", "sata", "scsi", "sas", "raid", "ide"} {
		live := Facts{Number: 1, Model: "Disco", Serial: "ABC", SizeBytes: 256 << 30, Bus: bus}
		sel := Selection{Number: 1, Model: live.Model, Serial: live.Serial, SizeBytes: live.SizeBytes}
		if !IsInternal(live) || Visible(live, true) {
			t.Fatalf("%s não deveria aparecer: %+v", bus, live)
		}
		if err := AllowWrite(live, sel, live.SizeBytes); err == nil {
			t.Fatalf("AllowWrite aceitou disco interno %s", bus)
		}
		if err := Authorize(live, sel, live.SizeBytes, true); err == nil {
			t.Fatalf("Authorize aceitou disco interno %s", bus)
		}
	}
}

func TestEmptySerialNeedsFlashAndSignature(t *testing.T) {
	live := Facts{
		Number: 1, Model: "Cruzer", Bus: "usb", PhysicalBus: "usb", Removable: true,
		SizeBytes: 16 << 30, Signature: "mbr:aabbccdd",
	}
	sel := Selection{Number: 1, Model: "Cruzer", SizeBytes: live.SizeBytes, Signature: "MBR:{AABBCCDD}"}
	if err := AllowWrite(live, sel, live.SizeBytes); err != nil {
		t.Fatal(err)
	}
	sel.Signature = ""
	if err := AllowWrite(live, sel, live.SizeBytes); err == nil {
		t.Fatal("assinatura ausente tem de recusar")
	}
	sel.Signature = "gpt:11111111-2222-3333-4444-555555555555"
	if err := AllowWrite(live, sel, live.SizeBytes); err == nil {
		t.Fatal("assinatura diferente tem de recusar")
	}
	big := live
	big.SizeBytes = LargeDisk + 1
	sel = Selection{Number: 1, Model: "Cruzer", SizeBytes: big.SizeBytes, Signature: big.Signature}
	if err := AllowWrite(big, sel, big.SizeBytes); err == nil {
		t.Fatal("sem série, disco grande tem de recusar")
	}
	hd := sampleHD()
	hd.Serial = ""
	sel = Selection{Number: hd.Number, Model: hd.Model, SizeBytes: hd.SizeBytes, Signature: "gpt:abc"}
	hd.Signature = "gpt:abc"
	if err := AllowWrite(hd, sel, hd.SizeBytes); err == nil {
		t.Fatal("sem série, HD externo tem de recusar mesmo com assinatura igual")
	}
}

func TestExtraSentenceAndWait(t *testing.T) {
	got := ExtraSentence(466 << 30)
	if !strings.Contains(got, "Entendo que todos os dados deste disco de ") || !strings.HasSuffix(got, " serão apagados") {
		t.Fatal(got)
	}
	if !strings.Contains(got, "GB") {
		t.Fatal(got)
	}
	start := time.Unix(1_700_000_000, 0)
	if WaitDone(start, start.Add(ExtraWait-time.Millisecond)) {
		t.Fatal("a espera ainda não acabou")
	}
	if !WaitDone(start, start.Add(ExtraWait)) {
		t.Fatal("a espera acabou")
	}
	if WaitDone(time.Time{}, start) {
		t.Fatal("sem início não libera")
	}
}
