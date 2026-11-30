//go:build windows

// A confirmação extra roda neste processo, o que grava o disco.
// O bit extraConfirmed do arquivo de pedido é ignorado de propósito:
// quem edita o JSON não pula a frase nem a contagem.
package confirmui

import (
	"runtime"
	"time"
	"unsafe"

	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
	"golang.org/x/sys/windows"
)

const (
	wmDestroy = 0x0002
	wmClose   = 0x0010
	wmCommand = 0x0111
	wmSetFont = 0x0030
	wmTick    = 0x8005
	wsChild   = 0x40000000
	wsVisible = 0x10000000
	wsBorder  = 0x00800000
	wsCaption = 0x00C00000
	wsSysMenu = 0x00080000
	bsPush    = 0x00000000
	swShow    = 5
	idEdit    = 1
	idButton  = 2
	idText    = 3
	idWait    = 4
)

var user32 = windows.NewLazySystemDLL("user32.dll")
var gdi32 = windows.NewLazySystemDLL("gdi32.dll")

type askState struct {
	hwnd, edit, button, wait, font uintptr
	phrase                         string
	started                        time.Time
	ok                             bool
}

func Ask(size uint64) bool {
	runtime.LockOSThread()
	st := &askState{phrase: diskfilter.ExtraSentence(size), started: time.Now()}
	class, _ := windows.UTF16PtrFromString("YamiOSConfirmExtra")
	title, _ := windows.UTF16PtrFromString("Confirmação extra — YAMI OS")
	proc := windows.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		return st.proc(hwnd, msg, wparam, lparam)
	})
	cursor, _, _ := user32.NewProc("LoadCursorW").Call(0, 32512)
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cls := wndClass{size: uint32(unsafe.Sizeof(wndClass{})), style: 3, proc: proc, cursor: cursor, instance: instance, class: class}
	user32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&cls)))
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)), wsCaption|wsSysMenu, 200, 200, 640, 280, 0, 0, instance, 0)
	if hwnd == 0 {
		return false
	}
	st.hwnd = hwnd
	face, _ := windows.UTF16PtrFromString("Segoe UI")
	st.font, _, _ = gdi32.NewProc("CreateFontW").Call(^uintptr(15), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	st.wait = st.child("STATIC", "Espere 5 segundos.", idWait, 16, 16, 590, 24)
	st.child("STATIC", st.phrase, idText, 16, 48, 590, 48)
	st.edit = st.child("EDIT", "", idEdit, 16, 110, 590, 28)
	st.button = st.child("BUTTON", "Confirmar e gravar", idButton, 16, 156, 220, 36)
	user32.NewProc("EnableWindow").Call(st.button, 0)
	user32.NewProc("ShowWindow").Call(hwnd, swShow)
	go st.tick()
	var m struct {
		hwnd           uintptr
		message        uint32
		wparam, lparam uintptr
		time           uint32
		pt             struct{ x, y int32 }
	}
	get := user32.NewProc("GetMessageW")
	tr := user32.NewProc("TranslateMessage")
	dp := user32.NewProc("DispatchMessageW")
	for {
		r, _, _ := get.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		tr.Call(uintptr(unsafe.Pointer(&m)))
		dp.Call(uintptr(unsafe.Pointer(&m)))
	}
	return st.ok
}

func (st *askState) child(class, text string, id, x, y, w, h uintptr) uintptr {
	c, _ := windows.UTF16PtrFromString(class)
	t, _ := windows.UTF16PtrFromString(text)
	hwnd, _, _ := user32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), wsChild|wsVisible|wsBorder, x, y, w, h, st.hwnd, id, 0, 0)
	user32.NewProc("SendMessageW").Call(hwnd, wmSetFont, st.font, 1)
	return hwnd
}

func (st *askState) tick() {
	for !diskfilter.WaitDone(st.started, time.Now()) {
		time.Sleep(200 * time.Millisecond)
		if st.hwnd == 0 {
			return
		}
	}
	user32.NewProc("PostMessageW").Call(st.hwnd, wmTick, 0, 0)
}

func (st *askState) proc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmTick:
		user32.NewProc("SetWindowTextW").Call(st.wait, uintptr(unsafe.Pointer(utf("Digite a frase abaixo, exatamente como está."))))
		user32.NewProc("EnableWindow").Call(st.button, 1)
		return 0
	case wmCommand:
		if wparam&0xFFFF == idButton {
			if !diskfilter.WaitDone(st.started, time.Now()) {
				return 0
			}
			buf := make([]uint16, 400)
			n, _, _ := user32.NewProc("GetWindowTextW").Call(st.edit, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
			got := windows.UTF16ToString(buf[:n])
			if trim(got) != st.phrase {
				body := utf("Digite exatamente: " + st.phrase)
				title := utf("YAMI OS")
				user32.NewProc("MessageBoxW").Call(hwnd, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x30)
				return 0
			}
			st.ok = true
			user32.NewProc("DestroyWindow").Call(hwnd)
		}
		return 0
	case wmClose:
		user32.NewProc("DestroyWindow").Call(hwnd)
		return 0
	case wmDestroy:
		st.hwnd = 0
		user32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	r, _, _ := user32.NewProc("DefWindowProcW").Call(hwnd, msg, wparam, lparam)
	return r
}

type wndClass struct {
	size, style uint32
	proc        uintptr
	clsExtra    int32
	wndExtra    int32
	instance    uintptr
	icon        uintptr
	cursor      uintptr
	background  uintptr
	menu        *uint16
	class       *uint16
	small       uintptr
}

func utf(s string) *uint16 {
	p, _ := windows.UTF16PtrFromString(s)
	return p
}

func trim(s string) string {
	for len(s) > 0 && (s[0] == ' ' || s[0] == '\n' || s[0] == '\r' || s[0] == '\t') {
		s = s[1:]
	}
	for len(s) > 0 && (s[len(s)-1] == ' ' || s[len(s)-1] == '\n' || s[len(s)-1] == '\r' || s[len(s)-1] == '\t') {
		s = s[:len(s)-1]
	}
	return s
}
