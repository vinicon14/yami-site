// Filtro de discos. Pendrive e cartão aparecem sozinhos. HD e SSD externos
// só entram se a pessoa pedir, e o disco do Windows nunca entra.
package diskfilter

import "strings"

// LargeDisk é o limite a partir do qual a gravação pede a confirmação extra.
// O valor é exclusivo: um disco deste tamanho ainda não é "grande".
const LargeDisk = 128 << 30

type Volume struct {
	Letter     string
	Label      string
	FileSystem string
	Size       uint64
	Free       uint64
}

func (v Volume) Used() uint64 {
	if v.Size < v.Free {
		return 0
	}
	return v.Size - v.Free
}

type Partition struct {
	Index int
	Type  string
	Size  uint64
	Boot  bool
}

type Facts struct {
	Number        int
	Model         string
	Serial        string
	Signature     string
	SizeBytes     uint64
	Bus           string
	PhysicalBus   string
	Removable     bool
	External      bool
	Fixed         bool
	Rotation      string
	Virtual       bool
	System        bool
	Boot          bool
	WindowsVolume bool
	Volumes       []Volume
	Partitions    []Partition
}

func (f Facts) blocked() bool {
	return f.System || f.Boot || f.WindowsVolume || f.Virtual || f.Number < 0
}

// IsFlash só quando o Get-PhysicalDisk confirma USB, SD ou MMC, o
// Win32_DiskDrive diz Removable Media, o disco tem até 128 GiB e não há
// sinal de HDD ou SSD. Sem essa confirmação, não é pendrive.
func IsFlash(f Facts) bool {
	if f.blocked() || f.SizeBytes == 0 || f.SizeBytes > LargeDisk {
		return false
	}
	if f.External || f.Fixed || !f.Removable {
		return false
	}
	switch f.Rotation {
	case "hdd", "ssd":
		return false
	}
	switch NormalizeBus(f.PhysicalBus) {
	case "usb", "sd", "mmc":
		return true
	default:
		return false
	}
}

// IsInternal é NVMe, SATA, ATA, IDE, SCSI, SAS, RAID e o restante que não
// seja USB, SD, MMC, Thunderbolt ou 1394.
func IsInternal(f Facts) bool {
	if f.blocked() || f.SizeBytes == 0 || f.External {
		return false
	}
	if usbFamily(f.Bus) || usbFamily(f.PhysicalBus) {
		return false
	}
	return true
}

// IsExternalDrive é disco USB, Thunderbolt ou 1394 que não é pendrive.
func IsExternalDrive(f Facts) bool {
	if f.blocked() || f.SizeBytes == 0 || IsFlash(f) || IsInternal(f) {
		return false
	}
	return usbFamily(f.Bus) || usbFamily(f.PhysicalBus)
}

func usbFamily(bus string) bool {
	switch NormalizeBus(bus) {
	case "usb", "sd", "mmc", "1394", "thunderbolt":
		return true
	default:
		return false
	}
}

func NormalizeBus(bus string) string {
	s := strings.ToLower(strings.TrimSpace(bus))
	switch s {
	case "7", "usb":
		return "usb"
	case "12", "sd":
		return "sd"
	case "13", "mmc":
		return "mmc"
	case "4", "1394", "firewire":
		return "1394"
	case "11", "sata":
		return "sata"
	case "17", "nvme":
		return "nvme"
	case "10", "sas":
		return "sas"
	case "8", "raid":
		return "raid"
	case "1", "scsi":
		return "scsi"
	case "3", "ata", "ide":
		return "ide"
	case "9", "iscsi":
		return "iscsi"
	}
	if strings.Contains(s, "thunder") {
		return "thunderbolt"
	}
	return s
}

// Visible é o que a lista mostra. showExternal revela HD/SSD externos.
func Visible(f Facts, showExternal bool) bool {
	if IsFlash(f) {
		return true
	}
	return showExternal && IsExternalDrive(f)
}

// NeedsExtra vale para disco grande ou que não é pendrive/cartão.
func NeedsExtra(f Facts) bool {
	if f.SizeBytes > LargeDisk {
		return true
	}
	return !IsFlash(f)
}

func Classify(model, iface, media, pnp string, system, boot bool) Facts {
	model = strings.TrimSpace(model)
	iface = strings.ToLower(strings.TrimSpace(iface))
	media = strings.ToLower(media)
	pnpU := strings.ToUpper(pnp)
	bus := "outro"
	switch {
	case strings.Contains(pnpU, "USB\\") || iface == "usb":
		bus = "usb"
	case strings.Contains(pnpU, "SD\\") || strings.Contains(iface, "sd"):
		bus = "sd"
	case strings.Contains(iface, "mmc"):
		bus = "mmc"
	case strings.Contains(iface, "1394"):
		bus = "1394"
	case strings.Contains(iface, "nvme"):
		bus = "nvme"
	case iface == "scsi":
		bus = "scsi"
	case iface == "ide" || iface == "ata":
		bus = "ide"
	}
	removable := strings.Contains(media, "removable")
	external := strings.Contains(media, "external")
	fixed := strings.Contains(media, "fixed")
	virtual := strings.Contains(strings.ToLower(model), "virtual") ||
		strings.Contains(pnpU, "VIRTUAL") ||
		strings.Contains(pnpU, "VEN_MSFT")
	if virtual {
		bus = "virtual"
	}
	return Facts{
		Model:     model,
		Bus:       bus,
		Removable: removable,
		External:  external,
		Fixed:     fixed,
		Virtual:   virtual,
		System:    system,
		Boot:      boot,
	}
}
