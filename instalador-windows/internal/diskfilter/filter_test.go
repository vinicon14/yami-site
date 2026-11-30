package diskfilter

import "testing"

func disk(bus string, removable, external, system, boot bool, size uint64) Facts {
	return Facts{
		Number: 1, Model: "Cruzer", SizeBytes: size, Bus: bus,
		Removable: removable, External: external, System: system, Boot: boot,
	}
}

func TestListableOnlyExternal(t *testing.T) {
	if !Listable(disk("usb", false, false, false, false, 8<<30)) {
		t.Fatal("USB fixo (HD de gaveta) deve aparecer")
	}
	if !Listable(disk("scsi", true, false, false, false, 8<<30)) {
		t.Fatal("removível deve aparecer")
	}
	if !Listable(disk("sd", false, false, false, false, 32<<30)) {
		t.Fatal("SD deve aparecer")
	}
	if !Listable(disk("mmc", false, false, false, false, 32<<30)) {
		t.Fatal("MMC deve aparecer")
	}
	if Listable(disk("nvme", false, false, false, false, 512<<30)) {
		t.Fatal("NVMe interno não pode aparecer")
	}
	if Listable(disk("sata", false, false, false, false, 512<<30)) {
		t.Fatal("SATA interno não pode aparecer")
	}
	if Listable(disk("usb", true, false, false, false, 0)) {
		t.Fatal("tamanho zero não entra")
	}
}

func TestNeverSystemOrBoot(t *testing.T) {
	cases := []Facts{
		disk("usb", true, true, true, false, 32<<30),
		disk("usb", true, true, false, true, 32<<30),
		disk("sd", true, true, true, true, 8<<30),
		{Number: 0, Bus: "usb", Removable: true, SizeBytes: 8 << 30, System: true},
	}
	for _, f := range cases {
		if Listable(f) || Writable(f) {
			t.Fatalf("disco de sistema/boot foi aceito: %+v", f)
		}
	}
	virt := Classify("Msft Virtual Disk", "SCSI", "Fixed hard disk media", `SCSI\DISK&VEN_MSFT&PROD_VIRTUAL`, false, false)
	virt.Number = 2
	virt.SizeBytes = 8 << 30
	if Listable(virt) || Writable(virt) {
		t.Fatal("disco virtual não pode ser gravado")
	}
}

func TestClassifyUSBExternal(t *testing.T) {
	f := Classify("Samsung PSSD", "USB", "External hard disk media", `USB\VID_04E8&PID_61F5`, false, false)
	f.Number = 3
	f.SizeBytes = 500 << 30
	if f.Bus != "usb" || !f.External || !Listable(f) {
		t.Fatalf("classificação = %+v", f)
	}
	internal := Classify("WDC", "IDE", "Fixed hard disk media", `SCSI\DISK&VEN_WDC`, false, false)
	internal.Number = 0
	internal.SizeBytes = 1 << 40
	if Listable(internal) {
		t.Fatal("HD interno classificado como gravável")
	}
}
