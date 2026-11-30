package ext4

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestLabelAndConfInImage(t *testing.T) {
	fs, err := New(16 << 20)
	if err != nil {
		t.Fatal(err)
	}
	if fs.SizeBytes() != 16<<20 {
		t.Fatalf("tamanho %d", fs.SizeBytes())
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "p.img")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := fs.Materialize(f); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(raw[1024+0x78 : 1024+0x78+len(Label)]); got != Label {
		t.Fatalf("rótulo %q", got)
	}
	magic := uint16(raw[1024+0x38]) | uint16(raw[1024+0x39])<<8
	if magic != 0xEF53 {
		t.Fatalf("magic %#x", magic)
	}
	if !strings.Contains(string(raw), Conf) {
		t.Fatal("persistence.conf não está na imagem")
	}
	if _, err := exec.LookPath("e2fsck"); err != nil {
		t.Skip("e2fsck não está instalado")
	}
	check := exec.Command("e2fsck", "-fn", path)
	out, err := check.CombinedOutput()
	if err != nil {
		t.Fatalf("e2fsck: %v\n%s", err, out)
	}
	cat := exec.Command("debugfs", "-R", "cat persistence.conf", path)
	body, err := cat.Output()
	if err != nil {
		t.Fatalf("debugfs: %v\n%s", err, body)
	}
	if string(body) != Conf {
		t.Fatalf("conteúdo %q", body)
	}
	dump := exec.Command("dumpe2fs", "-h", path)
	info, err := dump.Output()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(info), "persistence") {
		t.Fatalf("dumpe2fs:\n%s", info)
	}
}

func TestMultiGroup(t *testing.T) {
	if _, err := exec.LookPath("e2fsck"); err != nil {
		t.Skip("e2fsck não está instalado")
	}
	// 200 MiB cobre dois grupos; 400 MiB inclui o grupo 2, sem superbloco esparso.
	for _, size := range []int64{200 << 20, 400 << 20} {
		fs, err := New(size)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "p.img")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := fs.Materialize(f); err != nil {
			t.Fatal(err)
		}
		f.Close()
		out, err := exec.Command("e2fsck", "-fn", path).CombinedOutput()
		if err != nil {
			t.Fatalf("e2fsck %d: %v\n%s", size, err, out)
		}
		body, err := exec.Command("debugfs", "-R", "cat persistence.conf", path).Output()
		if err != nil || string(body) != Conf {
			t.Fatalf("debugfs %d: %v %q", size, err, body)
		}
	}
}

func TestRejectsTinyVolume(t *testing.T) {
	if _, err := New(1 << 20); err == nil {
		t.Fatal("1 MiB não cabe o ext4 mínimo")
	}
}
