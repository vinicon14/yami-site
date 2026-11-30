//go:build windows

package engine

import (
	"fmt"
	"io"
	"os"

	"github.com/vinicon14/yami-site/instalador-windows/internal/confirmui"
	"github.com/vinicon14/yami-site/instalador-windows/internal/copytext"
	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
	"github.com/vinicon14/yami-site/instalador-windows/internal/ext4"
	"github.com/vinicon14/yami-site/instalador-windows/internal/job"
	"github.com/vinicon14/yami-site/instalador-windows/internal/partition"
	"github.com/vinicon14/yami-site/instalador-windows/internal/rawdisk"
	"github.com/vinicon14/yami-site/instalador-windows/internal/verify"
	"github.com/vinicon14/yami-site/instalador-windows/internal/windisk"
	"golang.org/x/sys/windows"
)

// Run é o processo elevado: confere de novo o disco e o arquivo, grava, relê e cria a persistência.
func Run(path string) int {
	var task job.File
	if err := job.ReadFile(path, &task); err != nil {
		return 1
	}
	fail := func(message string) int {
		_ = job.Write(task.StatusPath, job.Status{Phase: job.PhaseError, Message: message, Percent: 0})
		return 1
	}
	if !elevated() {
		return fail("A gravação não está em modo administrador. Nada foi apagado.")
	}
	_ = job.Write(task.StatusPath, job.Status{Phase: job.PhaseWrite, Message: "Conferindo o disco…", Percent: 0})
	sel := diskfilter.Selection{
		Number: task.DiskNumber, Model: task.Model, Serial: task.Serial,
		Signature: task.Signature, SizeBytes: task.DiskBytes,
	}
	live, err := windisk.Recheck(sel)
	if err != nil {
		return fail(err.Error())
	}
	promptAccepted := false
	if diskfilter.NeedsExtra(live) {
		if !confirmui.Ask(live.SizeBytes) {
			return fail("A confirmação extra foi cancelada neste processo. Nada foi apagado.")
		}
		promptAccepted = true
	}
	iso, err := os.Open(task.IsoPath)
	if err != nil {
		return fail("Não encontrei a ISO baixada. Nada foi apagado.")
	}
	sum, err := verify.Sum(iso)
	iso.Close()
	if err != nil || !verify.Equal(sum, task.SHA256) {
		return fail("O arquivo baixado não confere com o sha256. Nada foi apagado.")
	}
	info, err := os.Stat(task.IsoPath)
	if err != nil || info.Size() != task.Size {
		return fail("O tamanho da ISO não confere. Nada foi apagado.")
	}
	disk, err := rawdisk.Open(task.DiskNumber)
	if err != nil {
		return fail(err.Error())
	}
	defer disk.Close()
	if err := diskfilter.Authorize(live, sel, uint64(disk.Length()), promptAccepted); err != nil {
		return fail(err.Error())
	}
	if disk.Length() < task.Size+partition.MinPartitionBytes+1<<20 {
		return fail("Este disco é pequeno demais para a ISO e a partição de persistência. Nada foi apagado.")
	}
	if err := disk.Prepare(); err != nil {
		return fail(err.Error())
	}
	_ = job.Write(task.StatusPath, job.Status{Phase: job.PhaseWrite, Message: copytext.PhaseWrite, Total: task.Size})
	src, err := os.Open(task.IsoPath)
	if err != nil {
		return fail(err.Error())
	}
	err = disk.WriteFrom(src, task.Size, func(done, total int64) {
		_ = job.Write(task.StatusPath, job.Status{
			Phase: job.PhaseWrite, Done: done, Total: total, Percent: percent(done, total), Message: copytext.PhaseWrite,
		})
	})
	src.Close()
	if err != nil {
		return fail(err.Error())
	}
	_ = job.Write(task.StatusPath, job.Status{Phase: job.PhaseVerifyWrite, Message: copytext.PhaseVerifyWrite, Total: task.Size})
	got, err := disk.HashPrefix(task.Size, func(done, total int64) {
		_ = job.Write(task.StatusPath, job.Status{
			Phase: job.PhaseVerifyWrite, Done: done, Total: total, Percent: percent(done, total), Message: copytext.PhaseVerifyWrite,
		})
	})
	if err != nil {
		return fail(err.Error())
	}
	if !verify.Equal(got, task.SHA256) {
		return fail("A gravação não conferiu com a ISO. O disco pode ter ficado incompleto. A partição de persistência não foi criada.")
	}
	_ = job.Write(task.StatusPath, job.Status{Phase: job.PhasePartition, Message: copytext.PhasePartition, Percent: 10})
	if err := addPersistence(disk, task); err != nil {
		return fail("A ISO foi gravada e conferida, mas a partição de persistência falhou: " + err.Error() + " O pendrive ainda pode iniciar o YAMI OS.")
	}
	if err := disk.Sync(); err != nil {
		return fail(err.Error())
	}
	_ = job.Write(task.StatusPath, job.Status{Phase: job.PhaseDone, Percent: 100, Message: copytext.FinalMessage})
	return 0
}

func addPersistence(disk *rawdisk.Disk, task job.File) error {
	f, err := os.Open(task.IsoPath)
	if err != nil {
		return err
	}
	table := make([]byte, 34*512)
	if _, err := io.ReadFull(f, table); err != nil {
		f.Close()
		return fmt.Errorf("não li a tabela da ISO: %w", err)
	}
	f.Close()
	sectors := uint64(disk.Length() / 512)
	res, err := partition.Append(table, sectors, task.Size)
	if err != nil {
		return err
	}
	for _, patch := range res.Patches {
		if _, err := disk.WriteAt(patch.Data, int64(patch.LBA)*512); err != nil {
			return err
		}
	}
	fs, err := ext4.New(res.Partition.Bytes())
	if err != nil {
		return err
	}
	base := res.Partition.Offset()
	err = fs.WriteAtProgress(offsetWriter{disk: disk, base: base}, func(done, total int) {
		pct := 10
		if total > 0 {
			pct = 10 + done*90/total
		}
		_ = job.Write(task.StatusPath, job.Status{Phase: job.PhasePartition, Percent: pct, Message: copytext.PhasePartition})
	})
	return err
}

type offsetWriter struct {
	disk *rawdisk.Disk
	base int64
}

func (o offsetWriter) WriteAt(p []byte, off int64) (int, error) {
	return o.disk.WriteAt(p, o.base+off)
}

func percent(done, total int64) int {
	if total <= 0 {
		return 0
	}
	p := int(done * 100 / total)
	if p > 100 {
		return 100
	}
	if p < 0 {
		return 0
	}
	return p
}

func elevated() bool {
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token); err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}
