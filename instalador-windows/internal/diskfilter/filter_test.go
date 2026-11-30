package diskfilter

import "testing"

func disk(bus string, removable, external, system, boot bool, size uint64) Facts {
	f := Facts{
		Number: 1, Model: "Cruzer", SizeBytes: size, Bus: bus,
		Removable: removable, External: external, System: system, Boot: boot,
	}
	if bus == "usb" || bus == "sd" || bus == "mmc" {
		f.PhysicalBus = bus
	}
	return f
}

func TestDefaultListIsOnlyRemovable(t *testing.T) {
	flash := disk("usb", true, false, false, false, 16<<30)
	if !Visible(flash, false) || !IsFlash(flash) {
		t.Fatal("pendrive USB removível deve aparecer")
	}
	hd := disk("usb", false, true, false, false, 466<<30)
	if Visible(hd, false) {
		t.Fatal("HD externo de 466 GB não pode aparecer por padrão")
	}
	if !Visible(hd, true) || !IsExternalDrive(hd) {
		t.Fatal("HD externo aparece só com a opção ligada")
	}
	fixedUSB := disk("usb", false, false, false, false, 32<<30)
	if Visible(fixedUSB, false) || !Visible(fixedUSB, true) {
		t.Fatal("USB não removível fica atrás da opção de HD/SSD")
	}
	sd := disk("sd", true, false, false, false, 32<<30)
	if !Visible(sd, false) {
		t.Fatal("cartão SD removível deve aparecer")
	}
	if Visible(disk("nvme", false, false, false, false, 512<<30), true) {
		t.Fatal("NVMe interno não entra nem com a opção")
	}
	if Visible(disk("sata", false, false, false, false, 512<<30), true) {
		t.Fatal("SATA interno não entra nem com a opção")
	}
	if Visible(disk("usb", true, false, false, false, 0), false) {
		t.Fatal("tamanho zero não entra")
	}
}

func TestNeverSystemBootOrWindowsVolume(t *testing.T) {
	cases := []Facts{
		disk("usb", true, false, true, false, 32<<30),
		disk("usb", true, false, false, true, 16<<30),
		disk("sd", true, false, true, true, 8<<30),
		{Number: 2, Bus: "usb", Removable: true, SizeBytes: 16 << 30, WindowsVolume: true},
		{Number: 3, Bus: "usb", External: true, SizeBytes: 466 << 30, WindowsVolume: true},
	}
	for _, f := range cases {
		if Visible(f, true) || IsFlash(f) || IsExternalDrive(f) {
			t.Fatalf("disco protegido foi aceito: %+v", f)
		}
	}
	virt := Classify("Msft Virtual Disk", "SCSI", "Fixed hard disk media", `SCSI\DISK&VEN_MSFT&PROD_VIRTUAL`, false, false)
	virt.Number = 2
	virt.SizeBytes = 8 << 30
	if Visible(virt, true) {
		t.Fatal("disco virtual não pode ser gravado")
	}
}

func TestClassifyExternalIsHiddenByDefault(t *testing.T) {
	f := Classify("Samsung PSSD", "USB", "External hard disk media", `USB\VID_04E8&PID_61F5`, false, false)
	f.Number = 3
	f.SizeBytes = 500 << 30
	if f.Bus != "usb" || !f.External || f.Removable {
		t.Fatalf("classificação = %+v", f)
	}
	if Visible(f, false) || !Visible(f, true) || !NeedsExtra(f) {
		t.Fatal("HD externo precisa da opção e da confirmação extra")
	}
	stick := Classify("Cruzer", "USB", "Removable Media", `USB\VID_0781`, false, false)
	stick.Number = 1
	stick.SizeBytes = 16 << 30
	stick.PhysicalBus = "USB"
	if !IsFlash(stick) || !Visible(stick, false) || NeedsExtra(stick) {
		t.Fatalf("pendrive = %+v", stick)
	}
	lying := Classify("WD Elements", "USB", "Removable Media", `USB\VID_1058`, false, false)
	lying.Number = 4
	lying.SizeBytes = 466 << 30
	if IsFlash(lying) || Visible(lying, false) || !Visible(lying, true) || !NeedsExtra(lying) {
		t.Fatal("HD USB marcado como Removable Media não pode entrar como pendrive")
	}
	fixed := Classify("Samsung", "USB", "Fixed hard disk media", `USB\DISK`, false, false)
	fixed.Number = 5
	fixed.SizeBytes = 32 << 30
	if !fixed.Fixed || IsFlash(fixed) || Visible(fixed, false) || !NeedsExtra(fixed) {
		t.Fatal("MediaType de disco fixo não é pendrive")
	}
	ssd := stick
	ssd.Rotation = "ssd"
	if IsFlash(ssd) || !NeedsExtra(ssd) || Visible(ssd, false) {
		t.Fatal("SSD indicado pelo Windows não entra na lista padrão")
	}
	unspecified := stick
	unspecified.PhysicalBus = ""
	unspecified.SizeBytes = 64 << 30
	if IsFlash(unspecified) || Visible(unspecified, false) || !Visible(unspecified, true) || !NeedsExtra(unspecified) {
		t.Fatal("Removable Media sem BusType USB/SD/MMC do Get-PhysicalDisk não é pendrive")
	}
}

func TestLargeThreshold(t *testing.T) {
	small := disk("usb", true, false, false, false, LargeDisk)
	if NeedsExtra(small) {
		t.Fatal("exatamente 128 GiB removível não pede a tela extra")
	}
	big := small
	big.SizeBytes = LargeDisk + 1
	if IsFlash(big) || Visible(big, false) || !Visible(big, true) || !NeedsExtra(big) {
		t.Fatal("acima de 128 GiB deixa de ser pendrive e exige a opção e a confirmação extra")
	}
	pocket := disk("usb", false, true, false, false, 32<<30)
	if !NeedsExtra(pocket) {
		t.Fatal("HD externo pequeno também pede a tela extra")
	}
}
