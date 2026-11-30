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

// IsFlash é só pendrive ou cartão pequeno. HD que o Windows chama de
// "Removable Media", disco fixo, externo, grande ou giratório não entra.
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
	switch f.Bus {
	case "usb", "sd", "mmc":
		return true
	default:
		return false
	}
}

// IsExternalDrive é o que não é pendrive pequeno: HD/SSD, disco grande,
// mídia fixa ou externa, ou barramento que não é USB/SD/MMC.
func IsExternalDrive(f Facts) bool {
	if f.blocked() || f.SizeBytes == 0 || IsFlash(f) {
		return false
	}
	return true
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
