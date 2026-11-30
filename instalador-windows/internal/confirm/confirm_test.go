package confirm

import (
	"testing"

	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
)

func hd() diskfilter.Facts {
	return diskfilter.Facts{
		Model: "WD Elements", SizeBytes: 466 << 30,
		Volumes: []diskfilter.Volume{{Letter: "E:", Label: "Arquivos"}},
	}
}

func TestAcceptedNeedsPhraseAndIdentity(t *testing.T) {
	disk := hd()
	size := diskfilter.FormatBytes(disk.SizeBytes)
	if !Accepted(true, "APAGAR", size, disk) {
		t.Fatal("tamanho exibido deveria confirmar")
	}
	if !Accepted(true, " APAGAR ", "466 GB", disk) {
		t.Fatal("466 GB deveria confirmar")
	}
	if !Accepted(true, "APAGAR", "e:", disk) {
		t.Fatal("a letra deveria confirmar")
	}
	if !Accepted(true, "APAGAR", "wd elements", disk) {
		t.Fatal("o nome deveria confirmar")
	}
	if !Accepted(true, "APAGAR", "Arquivos", disk) {
		t.Fatal("o rótulo deveria confirmar")
	}
	if Accepted(true, "APAGAR", "", disk) || Accepted(true, "apagar", size, disk) {
		t.Fatal("sem a identidade ou sem APAGAR não libera")
	}
	if Accepted(false, "APAGAR", size, disk) || Accepted(true, "APAGAR", "D:", disk) {
		t.Fatal("caixa desmarcada ou outra letra não libera")
	}
}
