// Filtro de discos. O disco em que o Windows está instalado ou de onde ele
// inicia nunca pode ser escolhido, mesmo que alguém marque outro modo.
package diskfilter

import "strings"

type Facts struct {
	Number    int
	Model     string
	SizeBytes uint64
	// Bus é um nome curto: usb, sd, mmc, 1394, scsi, sata, nvme, ide, virtual, outro.
	Bus       string
	Removable bool
	External  bool
	Virtual   bool
	System    bool
	Boot      bool
}

func (f Facts) blocked() bool {
	return f.System || f.Boot || f.Number < 0 || f.Virtual
}

// Listable é o que a janela mostra por padrão: só USB, cartão e disco externo.
func Listable(f Facts) bool {
	if f.blocked() || f.SizeBytes == 0 {
		return false
	}
	switch f.Bus {
	case "usb", "sd", "mmc", "1394":
		return true
	}
	return f.Removable || f.External
}

// Writable repete a trava. Um disco interno não entra, e o disco do Windows
// não entra nem quando Removable/External estão ligados.
func Writable(f Facts) bool {
	return Listable(f)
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
		Virtual:   virtual,
		System:    system,
		Boot:      boot,
	}
}
