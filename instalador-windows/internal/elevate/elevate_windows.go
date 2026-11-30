//go:build windows

package elevate

import (
	"fmt"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	seeMaskNoCloseProcess = 0x00000040
	swHide                = 0
	errorCancelled        = 1223
	waitTimeout           = 258
)

type shellExecuteInfo struct {
	cbSize  uint32
	fMask   uint32
	hwnd    uintptr
	verb    *uint16
	file    *uint16
	params  *uint16
	dir     *uint16
	show    int32
	instApp uintptr
	idList  uintptr
	class   *uint16
	key     uintptr
	hotKey  uint32
	icon    uintptr
	process uintptr
}

func init() {
	if unsafe.Sizeof(shellExecuteInfo{}) != 112 {
		panic("SHELLEXECUTEINFOW com tamanho inesperado")
	}
}

type Process struct {
	handle uintptr
}

func Start(exe, params string) (*Process, error) {
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return nil, err
	}
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return nil, err
	}
	arg, err := windows.UTF16PtrFromString(params)
	if err != nil {
		return nil, err
	}
	info := shellExecuteInfo{
		cbSize: uint32(unsafe.Sizeof(shellExecuteInfo{})),
		fMask:  seeMaskNoCloseProcess,
		verb:   verb,
		file:   file,
		params: arg,
		show:   swHide,
	}
	shell32 := windows.NewLazySystemDLL("shell32.dll")
	proc := shell32.NewProc("ShellExecuteExW")
	r, _, callErr := proc.Call(uintptr(unsafe.Pointer(&info)))
	if r == 0 {
		if errno, ok := callErr.(syscall.Errno); ok && errno == errorCancelled {
			return nil, fmt.Errorf("cancelado")
		}
		return nil, fmt.Errorf("o Windows não elevou o instalador: %v", callErr)
	}
	return &Process{handle: info.process}, nil
}

func (p *Process) Close() {
	if p != nil && p.handle != 0 {
		windows.CloseHandle(windows.Handle(p.handle))
		p.handle = 0
	}
}

// Exited diz se o processo elevado já terminou. Sem handle, devolve false.
func (p *Process) Exited() bool {
	if p == nil || p.handle == 0 {
		return false
	}
	kernel32 := windows.NewLazySystemDLL("kernel32.dll")
	wait, _, _ := kernel32.NewProc("WaitForSingleObject").Call(p.handle, 0)
	return wait == 0
}

func Cancelled(err error) bool {
	return err != nil && err.Error() == "cancelado"
}

// waitTimeout is referenced so the constant stays with the wait contract.
var _ = waitTimeout
