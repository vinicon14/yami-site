//go:build windows

package rawdisk

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	ioctlDiskGetDriveGeometry = 0x70000
	ioctlDiskGetLengthInfo    = 0x7405C
	ioctlDiskUpdateProperties = 0x70140
	ioctlVolumeDiskExtents    = 0x560000
	fsctlLockVolume           = 0x90018
	fsctlDismountVolume       = 0x90020
	fileFlagWriteThrough      = 0x80000000
	fileFlagNoBuffering       = 0x20000000
)

type Disk struct {
	Number int
	file   *os.File
	handle windows.Handle
	locks  []windows.Handle
	length int64
	sector uint32
}

func Open(number int) (*Disk, error) {
	path, err := windows.UTF16PtrFromString(fmt.Sprintf(`\\.\PhysicalDrive%d`, number))
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, fileFlagWriteThrough, 0)
	if err != nil {
		return nil, fmt.Errorf("não abri o disco %d (%v). A gravação precisa de administrador", number, err)
	}
	d := &Disk{Number: number, handle: h, file: os.NewFile(uintptr(h), fmt.Sprintf("PhysicalDrive%d", number)), sector: 512}
	if err := d.readGeometry(); err != nil {
		d.Close()
		return nil, err
	}
	if d.sector != 512 {
		d.Close()
		return nil, fmt.Errorf("este disco usa setores de %d bytes. O instalador grava ISOs híbridas de 512 bytes e parou antes de apagar qualquer coisa", d.sector)
	}
	return d, nil
}

func (d *Disk) Length() int64  { return d.length }
func (d *Disk) Sector() uint32 { return d.sector }

func (d *Disk) readGeometry() error {
	var geo [24]byte
	var n uint32
	if err := windows.DeviceIoControl(d.handle, ioctlDiskGetDriveGeometry, nil, 0, &geo[0], uint32(len(geo)), &n, nil); err != nil {
		return fmt.Errorf("não li a geometria do disco: %w", err)
	}
	if n >= 24 {
		d.sector = binary.LittleEndian.Uint32(geo[20:24])
	}
	var length [8]byte
	if err := windows.DeviceIoControl(d.handle, ioctlDiskGetLengthInfo, nil, 0, &length[0], 8, &n, nil); err != nil {
		return fmt.Errorf("não li o tamanho do disco: %w", err)
	}
	d.length = int64(binary.LittleEndian.Uint64(length[:]))
	if d.length <= 0 {
		return fmt.Errorf("tamanho do disco inválido")
	}
	return nil
}

// Prepare desmonta os volumes deste disco para a escrita crua não brigar com o Windows.
func (d *Disk) Prepare() error {
	handles, err := volumesOn(d.Number)
	if err != nil {
		return err
	}
	d.locks = handles
	for _, h := range handles {
		var n uint32
		_ = windows.DeviceIoControl(h, fsctlLockVolume, nil, 0, nil, 0, &n, nil)
		_ = windows.DeviceIoControl(h, fsctlDismountVolume, nil, 0, nil, 0, &n, nil)
	}
	return nil
}

func (d *Disk) WriteFrom(r io.Reader, size int64, progress func(done, total int64)) error {
	buf := make([]byte, 1<<20)
	var done int64
	for done < size {
		n, err := r.Read(buf)
		if n > 0 {
			if _, werr := d.file.WriteAt(buf[:n], done); werr != nil {
				return fmt.Errorf("falha ao gravar no disco: %w", werr)
			}
			done += int64(n)
			if progress != nil {
				progress(done, size)
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
	}
	if done != size {
		return fmt.Errorf("gravação incompleta (%d de %d)", done, size)
	}
	return d.file.Sync()
}

func (d *Disk) WriteAt(p []byte, off int64) (int, error) {
	return d.file.WriteAt(p, off)
}

func (d *Disk) Sync() error {
	if err := d.file.Sync(); err != nil {
		return err
	}
	var n uint32
	_ = windows.DeviceIoControl(d.handle, ioctlDiskUpdateProperties, nil, 0, nil, 0, &n, nil)
	return nil
}

// HashPrefix relê o disco, sem usar o cache, e calcula o sha256 dos primeiros n bytes.
func (d *Disk) HashPrefix(n int64, progress func(done, total int64)) (string, error) {
	path, err := windows.UTF16PtrFromString(fmt.Sprintf(`\\.\PhysicalDrive%d`, d.Number))
	if err != nil {
		return "", err
	}
	h, err := windows.CreateFile(path, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, fileFlagNoBuffering, 0)
	if err != nil {
		return "", fmt.Errorf("não consegui reler o disco para conferir: %w", err)
	}
	defer windows.CloseHandle(h)
	const chunk = 1 << 20
	raw, buf := aligned(chunk, 512)
	sum := sha256.New()
	var done int64
	for done < n {
		want := int64(chunk)
		if n-done < want {
			want = ((n - done + 511) / 512) * 512
		}
		var got uint32
		err := windows.ReadFile(h, buf[:int(want)], &got, nil)
		if err != nil && got == 0 {
			return "", fmt.Errorf("falha ao reler o disco: %w", err)
		}
		if got == 0 {
			return "", fmt.Errorf("releitura terminou em %d de %d", done, n)
		}
		take := int(got)
		if done+int64(take) > n {
			take = int(n - done)
		}
		sum.Write(buf[:take])
		done += int64(take)
		if progress != nil {
			progress(done, n)
		}
		// ReadFile sequencial avança o ponteiro. Se sobrou setor além de n, o loop acaba.
		if done >= n {
			break
		}
	}
	runtime.KeepAlive(raw)
	return hex.EncodeToString(sum.Sum(nil)), nil
}

func (d *Disk) Close() error {
	for _, h := range d.locks {
		windows.CloseHandle(h)
	}
	d.locks = nil
	if d.file != nil {
		err := d.file.Close()
		d.file = nil
		return err
	}
	return nil
}

func volumesOn(diskNumber int) ([]windows.Handle, error) {
	var name [windows.MAX_PATH + 1]uint16
	find, err := windows.FindFirstVolume(&name[0], uint32(len(name)))
	if err != nil {
		return nil, fmt.Errorf("não listei os volumes: %w", err)
	}
	defer windows.FindVolumeClose(find)
	var handles []windows.Handle
	for {
		vol := windows.UTF16ToString(name[:])
		if h, ok := openIfDisk(vol, diskNumber); ok {
			handles = append(handles, h)
		}
		err = windows.FindNextVolume(find, &name[0], uint32(len(name)))
		if err != nil {
			break
		}
	}
	return handles, nil
}

func openIfDisk(volume string, diskNumber int) (windows.Handle, bool) {
	path := trimSlash(volume)
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, false
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, false
	}
	buf := make([]byte, 256)
	var n uint32
	err = windows.DeviceIoControl(h, ioctlVolumeDiskExtents, nil, 0, &buf[0], uint32(len(buf)), &n, nil)
	if err != nil || n < 16 {
		windows.CloseHandle(h)
		return 0, false
	}
	count := binary.LittleEndian.Uint32(buf[0:4])
	match := false
	for i := uint32(0); i < count; i++ {
		off := 8 + int(i)*24
		if off+4 > len(buf) {
			break
		}
		if binary.LittleEndian.Uint32(buf[off:off+4]) == uint32(diskNumber) {
			match = true
			break
		}
	}
	if !match {
		windows.CloseHandle(h)
		return 0, false
	}
	return h, true
}

func trimSlash(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\\' || s[len(s)-1] == '/') {
		s = s[:len(s)-1]
	}
	return s
}

func aligned(size, align int) (raw, buf []byte) {
	raw = make([]byte, size+align)
	addr := uintptr(unsafe.Pointer(&raw[0]))
	off := int(align - int(addr%uintptr(align)))
	if off == align {
		off = 0
	}
	buf = raw[off : off+size]
	return raw, buf
}
