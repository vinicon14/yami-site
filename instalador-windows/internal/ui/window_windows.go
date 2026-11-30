//go:build windows

package ui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"

	"github.com/vinicon14/yami-site/instalador-windows/internal/confirm"
	"github.com/vinicon14/yami-site/instalador-windows/internal/copytext"
	"github.com/vinicon14/yami-site/instalador-windows/internal/diskfilter"
	"github.com/vinicon14/yami-site/instalador-windows/internal/elevate"
	"github.com/vinicon14/yami-site/instalador-windows/internal/fetch"
	"github.com/vinicon14/yami-site/instalador-windows/internal/job"
	"github.com/vinicon14/yami-site/instalador-windows/internal/manifest"
	"github.com/vinicon14/yami-site/instalador-windows/internal/theme"
	"github.com/vinicon14/yami-site/instalador-windows/internal/windisk"
	"golang.org/x/sys/windows"
)

const (
	wmDestroy        = 0x0002
	wmClose          = 0x0010
	wmPaint          = 0x000F
	wmErase          = 0x0014
	wmCommand        = 0x0111
	wmDrawItem       = 0x002B
	wmSetFont        = 0x0030
	wmCtlColorEdit   = 0x0133
	wmCtlColorList   = 0x0134
	wmCtlColorBtn    = 0x0135
	wmCtlColorStatic = 0x0138
	wmState          = 0x8001
	wmIdle           = 0x8002
	wmRefresh        = 0x8003
	wmTick           = 0x8004

	wsClipChildren = 0x02000000
	wsChild        = 0x40000000
	wsVisible      = 0x10000000
	wsBorder       = 0x00800000
	wsVScroll      = 0x00200000
	wsTabStop      = 0x00010000
	wsCaption      = 0x00C00000
	wsSysMenu      = 0x00080000
	wsMinimize     = 0x00020000
	bsOwnerDraw    = 0x0000000B
	bsAutoCheck    = 0x00000003
	esAutoHScroll  = 0x00000080
	lbsNotify      = 0x0001
	lbAddString    = 0x0180
	lbReset        = 0x0184
	lbGetSel       = 0x0188
	lbSetSel       = 0x0186
	bmGetCheck     = 0x00F0
	swShow         = 5

	idList      = 1001
	idRefresh   = 1002
	idCheck     = 1003
	idEdit      = 1004
	idGo        = 1005
	idPhase     = 1006
	idDetail    = 1007
	idInfo      = 1008
	idWarn      = 1009
	idExternal  = 1013
	idDanger    = 1014
	idData      = 1015
	idIdentity  = 1016
	idExtraBack = 1017
	idExtraGo   = 1018
	idExtraEdit = 1019
	idExtraBody = 1021
	idExtraWait = 1022
)

var (
	user32 = windows.NewLazySystemDLL("user32.dll")
	gdi32  = windows.NewLazySystemDLL("gdi32.dll")

	pRegister      = user32.NewProc("RegisterClassExW")
	pCreateWindow  = user32.NewProc("CreateWindowExW")
	pDefWindow     = user32.NewProc("DefWindowProcW")
	pGetMessage    = user32.NewProc("GetMessageW")
	pTranslate     = user32.NewProc("TranslateMessage")
	pDispatch      = user32.NewProc("DispatchMessageW")
	pIsDialog      = user32.NewProc("IsDialogMessageW")
	pPostQuit      = user32.NewProc("PostQuitMessage")
	pPostMessage   = user32.NewProc("PostMessageW")
	pSendMessage   = user32.NewProc("SendMessageW")
	pShowWindow    = user32.NewProc("ShowWindow")
	pUpdateWindow  = user32.NewProc("UpdateWindow")
	pBeginPaint    = user32.NewProc("BeginPaint")
	pEndPaint      = user32.NewProc("EndPaint")
	pFillRect      = user32.NewProc("FillRect")
	pDrawText      = user32.NewProc("DrawTextW")
	pFrameRect     = user32.NewProc("FrameRect")
	pGetClientRect = user32.NewProc("GetClientRect")
	pInvalidate    = user32.NewProc("InvalidateRect")
	pLoadCursor    = user32.NewProc("LoadCursorW")
	pMessageBox    = user32.NewProc("MessageBoxW")
	pEnableWindow  = user32.NewProc("EnableWindow")
	pSetText       = user32.NewProc("SetWindowTextW")
	pGetText       = user32.NewProc("GetWindowTextW")
	pGetMetrics    = user32.NewProc("GetSystemMetrics")
	pAdjustRect    = user32.NewProc("AdjustWindowRectEx")
	pGetDpi        = user32.NewProc("GetDpiForSystem")

	pSetBkMode    = gdi32.NewProc("SetBkMode")
	pSetTextColor = gdi32.NewProc("SetTextColor")
	pSetBkColor   = gdi32.NewProc("SetBkColor")
	pBrush        = gdi32.NewProc("CreateSolidBrush")
	pPen          = gdi32.NewProc("CreatePen")
	pSelect       = gdi32.NewProc("SelectObject")
	pDelete       = gdi32.NewProc("DeleteObject")
	pMoveTo       = gdi32.NewProc("MoveToEx")
	pLineTo       = gdi32.NewProc("LineTo")
	pRoundRect    = gdi32.NewProc("RoundRect")
	pPolyline     = gdi32.NewProc("Polyline")
	pCreateFont   = gdi32.NewProc("CreateFontW")
)

type point struct{ x, y int32 }
type rect struct{ left, top, right, bottom int32 }
type msg struct {
	hwnd           uintptr
	message        uint32
	wparam, lparam uintptr
	time           uint32
	pt             point
}
type paint struct {
	hdc          uintptr
	erase        int32
	rc           rect
	restore, inc int32
	reserved     [32]byte
}
type drawItem struct {
	ctlType, ctlID, itemID, itemAction, itemState uint32
	hwndItem, hdc                                 uintptr
	rc                                            rect
	itemData                                      uintptr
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

type view struct {
	hwnd, font, fontBold       uintptr
	list, refresh, check, edit uintptr
	goBtn, phase, detail, info uintptr
	warn, external, danger     uintptr
	data, identity             uintptr
	extraPanel, extraBody      uintptr
	extraEdit, extraCount      uintptr
	extraGo, extraBack         uintptr
	brushCanvas, brushSurface  uintptr
	brushEdit, brushLine       uintptr
	dpi, percent               int
	bar, header                rect
	shown                      []diskfilter.Facts
	all                        []diskfilter.Facts
	extraOn, extraReady        bool
	extraDisk                  diskfilter.Facts
	extraStart                 time.Time
	ctx                        context.Context
	cancel                     context.CancelFunc
	state                      struct {
		mu      chan struct{}
		phase   string
		detail  string
		percent int
		disks   []diskfilter.Facts
		reload  bool
		busy    bool
		err     error
	}
}

var app view

func init() {
	app.state.mu = make(chan struct{}, 1)
	app.state.mu <- struct{}{}
	if unsafe.Sizeof(msg{}) != 48 || unsafe.Sizeof(drawItem{}) != 64 || unsafe.Sizeof(wndClass{}) != 80 || unsafe.Sizeof(paint{}) != 72 {
		panic("struct Win32 com tamanho inesperado")
	}
}

func lock()   { <-app.state.mu }
func unlock() { app.state.mu <- struct{}{} }

func Run() error {
	runtime.LockOSThread()
	app.ctx, app.cancel = context.WithCancel(context.Background())
	defer app.cancel()
	dpi, _, _ := pGetDpi.Call()
	app.dpi = int(dpi)
	if app.dpi < 96 {
		app.dpi = 96
	}
	app.brushCanvas = mustBrush(theme.Canvas)
	app.brushSurface = mustBrush(theme.Surface)
	app.brushEdit = mustBrush(theme.Raised)
	app.brushLine = mustBrush(theme.Line)
	app.font = makeFont("Segoe UI", 16, 400)
	app.fontBold = makeFont("Segoe UI", 18, 600)

	className, _ := windows.UTF16PtrFromString("YamiOSInstalador")
	title, _ := windows.UTF16PtrFromString("Instalador do YAMI OS")
	cursor, _, _ := pLoadCursor.Call(0, 32512)
	instance, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	cls := wndClass{
		size: uint32(unsafe.Sizeof(wndClass{})), style: 3,
		proc: windows.NewCallback(windowProc), instance: instance,
		cursor: cursor, background: app.brushCanvas, class: className,
	}
	atom, _, err := pRegister.Call(uintptr(unsafe.Pointer(&cls)))
	if atom == 0 {
		return fmt.Errorf("não registrei a janela: %v", err)
	}
	style := uintptr(wsCaption | wsSysMenu | wsMinimize | wsClipChildren)
	client := rect{right: int32(sc(740)), bottom: int32(sc(760))}
	pAdjustRect.Call(uintptr(unsafe.Pointer(&client)), style, 0, 0)
	width := client.right - client.left
	height := client.bottom - client.top
	sx, _, _ := pGetMetrics.Call(0)
	sy, _, _ := pGetMetrics.Call(1)
	x := (int32(sx) - width) / 2
	y := (int32(sy) - height) / 2
	hwnd, _, err := pCreateWindow.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)), style, uintptr(x), uintptr(y), uintptr(width), uintptr(height), 0, 0, instance, 0)
	if hwnd == 0 {
		return fmt.Errorf("não abri a janela: %v", err)
	}
	app.hwnd = hwnd
	buildChildren(instance)
	pShowWindow.Call(hwnd, swShow)
	pUpdateWindow.Call(hwnd)
	pPostMessage.Call(hwnd, wmRefresh, 0, 0)
	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if d, _, _ := pIsDialog.Call(hwnd, uintptr(unsafe.Pointer(&m))); d != 0 {
			continue
		}
		pTranslate.Call(uintptr(unsafe.Pointer(&m)))
		pDispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
	return nil
}

func buildChildren(instance uintptr) {
	app.header = rect{right: int32(sc(740)), bottom: int32(sc(118))}
	app.phase = child("STATIC", "YAMI OS", wsChild|wsVisible, idPhase, 24, 128, 692, 24, instance)
	app.detail = child("STATIC", "Escolha um pendrive. HDs externos ficam ocultos. O disco do Windows não aparece.", wsChild|wsVisible, idDetail, 24, 148, 692, 36, instance)
	child("STATIC", "Pendrives e cartões", wsChild|wsVisible, 1011, 24, 188, 400, 18, instance)
	app.list = child("LISTBOX", "", wsChild|wsVisible|wsBorder|wsVScroll|wsTabStop|lbsNotify|0x0040, idList, 24, 208, 692, 110, instance)
	app.external = child("BUTTON", "Mostrar discos externos (HD/SSD)", wsChild|wsVisible|wsTabStop|bsAutoCheck, idExternal, 24, 326, 420, 22, instance)
	app.danger = child("STATIC", "Aviso: um HD ou SSD externo não é pendrive. Gravar apaga o disco inteiro, inclusive arquivos que não são do YAMI OS.", wsChild, idDanger, 24, 350, 692, 36, instance)
	app.refresh = child("BUTTON", "Atualizar discos", wsChild|wsVisible|wsTabStop|bsOwnerDraw, idRefresh, 24, 392, 180, 34, instance)
	app.info = child("STATIC", "Nenhum disco selecionado.", wsChild|wsVisible, idInfo, 220, 392, 496, 34, instance)
	app.data = child("STATIC", "", wsChild|wsVisible, idData, 24, 430, 692, 70, instance)
	app.check = child("BUTTON", "Entendo que este disco será apagado", wsChild|wsVisible|wsTabStop|bsAutoCheck, idCheck, 24, 506, 692, 22, instance)
	child("STATIC", "Digite APAGAR", wsChild|wsVisible, 1012, 24, 532, 160, 18, instance)
	app.edit = child("EDIT", "", wsChild|wsVisible|wsBorder|wsTabStop|esAutoHScroll, idEdit, 24, 552, 160, 30, instance)
	child("STATIC", "Digite o tamanho, a letra ou o nome", wsChild|wsVisible, 1023, 200, 532, 280, 18, instance)
	app.identity = child("EDIT", "", wsChild|wsVisible|wsBorder|wsTabStop|esAutoHScroll, idIdentity, 200, 552, 250, 30, instance)
	app.goBtn = child("BUTTON", "Baixar e gravar", wsChild|wsVisible|wsTabStop|bsOwnerDraw, idGo, 470, 548, 246, 36, instance)
	app.bar = rect{left: int32(sc(24)), top: int32(sc(700)), right: int32(sc(716)), bottom: int32(sc(720))}
	app.extraPanel = child("STATIC", "", wsChild|0x04000000, 1024, 16, 140, 708, 540, instance)
	app.extraBody = childOf(app.extraPanel, "STATIC", "", wsChild|wsVisible, idExtraBody, 16, 16, 676, 80, instance)
	app.extraCount = childOf(app.extraPanel, "STATIC", "", wsChild|wsVisible, idExtraWait, 16, 104, 676, 24, instance)
	app.extraEdit = childOf(app.extraPanel, "EDIT", "", wsChild|wsVisible|wsBorder|wsTabStop|esAutoHScroll, idExtraEdit, 16, 140, 676, 32, instance)
	app.extraBack = childOf(app.extraPanel, "BUTTON", "Voltar", wsChild|wsVisible|wsTabStop|bsOwnerDraw, idExtraBack, 16, 188, 160, 36, instance)
	app.extraGo = childOf(app.extraPanel, "BUTTON", "Confirmar e gravar", wsChild|wsVisible|wsTabStop|bsOwnerDraw, idExtraGo, 192, 188, 240, 36, instance)
	pEnableWindow.Call(app.extraGo, 0)
}

func child(class, text string, style, id, x, y, w, h uintptr, instance uintptr) uintptr {
	return childOf(app.hwnd, class, text, style, id, x, y, w, h, instance)
}

func childOf(parent uintptr, class, text string, style, id, x, y, w, h uintptr, instance uintptr) uintptr {
	c, _ := windows.UTF16PtrFromString(class)
	t, _ := windows.UTF16PtrFromString(text)
	hwnd, _, _ := pCreateWindow.Call(0, uintptr(unsafe.Pointer(c)), uintptr(unsafe.Pointer(t)), style, sc(x), sc(y), sc(w), sc(h), parent, id, instance, 0)
	pSendMessage.Call(hwnd, wmSetFont, app.font, 1)
	return hwnd
}

func sc(px uintptr) uintptr { return uintptr(int(px) * app.dpi / 96) }

func windowProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmErase:
		var rc rect
		pGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
		pFillRect.Call(wparam, uintptr(unsafe.Pointer(&rc)), app.brushCanvas)
		return 1
	case wmPaint:
		var ps paint
		hdc, _, _ := pBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		paintHeader(hdc)
		paintBar(hdc)
		pEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
		return 0
	case wmCommand:
		id := wparam & 0xFFFF
		code := (wparam >> 16) & 0xFFFF
		if id == idRefresh && code == 0 {
			refreshDisks()
		}
		if id == idGo && code == 0 {
			onGo()
		}
		if id == idExternal && code == 0 {
			fillList()
		}
		if id == idExtraGo && code == 0 {
			confirmExtra()
		}
		if id == idExtraBack && code == 0 {
			leaveExtra()
		}
		if id == idList && code == 1 {
			sel := int32(send(app.list, lbGetSel))
			if sel >= 0 {
				showSelected(int(sel))
			}
		}
		return 0
	case wmDrawItem:
		if item, ok := drawItemFrom(lparam); ok {
			paintButton(&item)
		}
		return 1
	case wmCtlColorStatic, wmCtlColorBtn:
		color := theme.MustBGR(theme.Ink)
		if lparam == app.danger || lparam == app.data || lparam == app.extraBody || lparam == app.extraCount {
			color = theme.MustBGR(theme.Danger)
		}
		pSetTextColor.Call(wparam, uintptr(color))
		pSetBkColor.Call(wparam, uintptr(theme.MustBGR(theme.Canvas)))
		return app.brushCanvas
	case wmCtlColorEdit, wmCtlColorList:
		pSetTextColor.Call(wparam, uintptr(theme.MustBGR(theme.Ink)))
		pSetBkColor.Call(wparam, uintptr(theme.MustBGR(theme.Raised)))
		return app.brushEdit
	case wmState:
		applyState()
		return 0
	case wmRefresh:
		refreshDisks()
		return 0
	case wmIdle:
		setBusy(false)
		return 0
	case wmTick:
		paintCountdown()
		return 0
	case wmClose:
		if busy() {
			alert("Espere a operação terminar.")
			return 0
		}
	case wmDestroy:
		app.cancel()
		pPostQuit.Call(0)
		return 0
	}
	r, _, _ := pDefWindow.Call(hwnd, msg, wparam, lparam)
	return r
}

func paintHeader(hdc uintptr) {
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&app.header)), app.brushSurface)
	pen, _, _ := pPen.Call(0, 1, uintptr(theme.MustBGR(theme.Line)))
	old, _, _ := pSelect.Call(hdc, pen)
	step := int32(sc(16))
	if step < 8 {
		step = 8
	}
	for x := app.header.left; x < app.header.right; x += step {
		pMoveTo.Call(hdc, uintptr(x), uintptr(app.header.top))
		pLineTo.Call(hdc, uintptr(x), uintptr(app.header.bottom))
	}
	for y := app.header.top; y < app.header.bottom; y += step {
		pMoveTo.Call(hdc, uintptr(app.header.left), uintptr(y))
		pLineTo.Call(hdc, uintptr(app.header.right), uintptr(y))
	}
	pSelect.Call(hdc, old)
	pDelete.Call(pen)

	ox, oy := int32(sc(24)), int32(sc(22))
	side := int32(sc(72))
	logo, _, _ := pBrush.Call(uintptr(theme.MustBGR(theme.Logo)))
	oldb, _, _ := pSelect.Call(hdc, logo)
	inkPen, _, _ := pPen.Call(0, sc(3), uintptr(theme.MustBGR(theme.OnAccent)))
	oldp, _, _ := pSelect.Call(hdc, inkPen)
	pRoundRect.Call(hdc, uintptr(ox), uintptr(oy), uintptr(ox+side), uintptr(oy+side), sc(16), sc(16))
	chevron(hdc, ox, oy, side, true)
	chevron(hdc, ox, oy, side, false)
	pSelect.Call(hdc, oldp)
	pSelect.Call(hdc, oldb)
	pDelete.Call(inkPen)
	pDelete.Call(logo)
	drawPixelWord(hdc, int(sc(112)), int(sc(36)), "YAMI")
	pSelect.Call(hdc, app.font)
	pSetBkMode.Call(hdc, 1)
	pSetTextColor.Call(hdc, uintptr(theme.MustBGR(theme.Muted)))
	sub := rect{left: int32(sc(112)), top: int32(sc(78)), right: int32(sc(420)), bottom: int32(sc(104))}
	draw(hdc, "instalador", &sub, 0)
}

func chevron(hdc uintptr, ox, oy, side int32, left bool) {
	// O logo do site é um quadrado com dois chevrons. A caixa de 240 vira `side`.
	s := func(px int32) int32 { return ox + px*side/240 }
	t := func(py int32) int32 { return oy + py*side/240 }
	var pts [3]point
	if left {
		pts = [3]point{{s(52), t(100)}, {s(78), t(118)}, {s(52), t(136)}}
	} else {
		pts = [3]point{{s(188), t(100)}, {s(162), t(118)}, {s(188), t(136)}}
	}
	pPolyline.Call(hdc, uintptr(unsafe.Pointer(&pts[0])), 3)
}

func drawPixelWord(hdc uintptr, x, y int, word string) {
	brush, _, _ := pBrush.Call(uintptr(theme.MustBGR(theme.Accent)))
	old, _, _ := pSelect.Call(hdc, brush)
	nullPen, _, _ := pPen.Call(0, 0, uintptr(theme.MustBGR(theme.Accent)))
	oldPen, _, _ := pSelect.Call(hdc, nullPen)
	px := sc(4)
	gap := sc(2)
	for i, ch := range word {
		rows := glyphs[ch]
		for row, bits := range rows {
			for col := 0; col < len(bits); col++ {
				if bits[col] != '1' {
					continue
				}
				l := int32(x + i*(5*int(px)+int(gap)) + col*int(px))
				t := int32(y + row*int(px))
				rc := rect{l, t, l + int32(px), t + int32(px)}
				pFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
			}
		}
	}
	pSelect.Call(hdc, oldPen)
	pSelect.Call(hdc, old)
	pDelete.Call(nullPen)
	pDelete.Call(brush)
}

var glyphs = map[rune][]string{
	'Y': {"10001", "10001", "01010", "00100", "00100", "00100", "00100"},
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"},
	'M': {"10001", "11011", "10101", "10001", "10001", "10001", "10001"},
	'I': {"11111", "00100", "00100", "00100", "00100", "00100", "11111"},
}

func paintBar(hdc uintptr) {
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&app.bar)), app.brushEdit)
	pFrameRect.Call(hdc, uintptr(unsafe.Pointer(&app.bar)), app.brushLine)
	pct := app.percent
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	if pct == 0 {
		return
	}
	fill := app.bar
	fill.right = fill.left + (fill.right-fill.left)*int32(pct)/100
	if fill.right <= fill.left {
		return
	}
	brush := mustBrush(theme.Accent)
	pFillRect.Call(hdc, uintptr(unsafe.Pointer(&fill)), brush)
	pDelete.Call(brush)
}

func drawItemFrom(p uintptr) (drawItem, bool) {
	if p == 0 {
		return drawItem{}, false
	}
	var item drawItem
	windows.NewLazySystemDLL("kernel32.dll").NewProc("RtlMoveMemory").Call(
		uintptr(unsafe.Pointer(&item)),
		p,
		unsafe.Sizeof(item),
	)
	return item, true
}

func paintButton(d *drawItem) {
	bg := theme.MustBGR(theme.Surface)
	fg := theme.MustBGR(theme.Ink)
	border := app.brushLine
	if d.ctlID == idGo || d.ctlID == idExtraGo {
		bg = theme.MustBGR(theme.Accent)
		fg = theme.MustBGR(theme.OnAccent)
		border = 0
	}
	if d.itemState&1 != 0 && (d.ctlID == idGo || d.ctlID == idExtraGo) {
		bg = theme.MustBGR(theme.AccentText)
	}
	brush := mustBrushRGB(bg)
	pFillRect.Call(d.hdc, uintptr(unsafe.Pointer(&d.rc)), brush)
	if border != 0 {
		pFrameRect.Call(d.hdc, uintptr(unsafe.Pointer(&d.rc)), border)
	}
	pDelete.Call(brush)
	pSelect.Call(d.hdc, app.fontBold)
	pSetBkMode.Call(d.hdc, 1)
	pSetTextColor.Call(d.hdc, uintptr(fg))
	draw(d.hdc, windowText(d.hwndItem), &d.rc, 0x25)
}

func applyState() {
	lock()
	phase, detail, pct := app.state.phase, app.state.detail, app.state.percent
	reload, disks, err := app.state.reload, append([]diskfilter.Facts(nil), app.state.disks...), app.state.err
	app.state.reload = false
	unlock()
	if phase != "" {
		setText(app.phase, phase)
	}
	if detail != "" {
		setText(app.detail, detail)
	}
	app.percent = pct
	pInvalidate.Call(app.hwnd, uintptr(unsafe.Pointer(&app.bar)), 1)
	if !reload {
		return
	}
	app.all = disks
	fillList()
	if err != nil {
		setText(app.detail, err.Error())
	}
}

func showSelected(i int) {
	if i < 0 || i >= len(app.shown) {
		return
	}
	f := app.shown[i]
	setText(app.info, fmt.Sprintf("Selecionado: %s, %s. Este disco será apagado.", f.Model, diskfilter.FormatBytes(f.SizeBytes)))
	setText(app.data, diskfilter.DescribeErase(f))
}

func fillList() {
	showExt := send(app.external, bmGetCheck) == 1
	showCtrl(app.danger, showExt)
	send(app.list, lbReset)
	app.shown = nil
	for _, f := range app.all {
		if !diskfilter.Visible(f, showExt) {
			continue
		}
		app.shown = append(app.shown, f)
		addString(app.list, fmt.Sprintf("%s  —  %s", f.Model, diskfilter.FormatBytes(f.SizeBytes)))
	}
	setText(app.data, "")
	setText(app.info, "Nenhum disco selecionado.")
	if len(app.shown) == 0 {
		if showExt {
			setText(app.detail, "Nenhum pendrive ou HD externo encontrado. O disco do Windows continua oculto.")
		} else {
			setText(app.detail, "Nenhum pendrive encontrado. HDs e SSDs externos ficam ocultos até você marcar a opção. O disco do Windows não entra na lista.")
		}
		return
	}
	if len(app.shown) == 1 {
		send(app.list, lbSetSel, 0)
		showSelected(0)
	}
}

func refreshDisks() {
	if busy() {
		return
	}
	setBusy(true)
	setUI("Discos", "Procurando pendrives…", 0)
	go func() {
		defer post(wmIdle)
		list, err := windisk.List()
		lock()
		app.state.disks = list
		app.state.err = err
		app.state.reload = true
		unlock()
		post(wmState)
	}()
}

func onGo() {
	if busy() {
		return
	}
	sel := int32(send(app.list, lbGetSel))
	if sel < 0 || int(sel) >= len(app.shown) {
		alert("Escolha o pendrive na lista.")
		return
	}
	disk := app.shown[sel]
	if !confirm.Accepted(send(app.check, bmGetCheck) == 1, windowText(app.edit), windowText(app.identity), disk) {
		alert("Marque a caixa, digite APAGAR e também o tamanho, a letra ou o nome deste disco: " + disk.Model + ", " + diskfilter.FormatBytes(disk.SizeBytes) + ".")
		return
	}
	if diskfilter.NeedsExtra(disk) {
		enterExtra(disk)
		return
	}
	setBusy(true)
	go install(disk, false)
}

func enterExtra(disk diskfilter.Facts) {
	app.extraOn = true
	app.extraReady = false
	app.extraDisk = disk
	app.extraStart = time.Now()
	setText(app.extraBody, diskfilter.ExtraSentence(disk.SizeBytes))
	setText(app.extraEdit, "")
	setText(app.extraCount, "Espere 5 segundos. Leia o que será apagado.")
	pEnableWindow.Call(app.extraGo, 0)
	showCtrl(app.extraPanel, true)
	go countdown(app.extraStart)
}

func leaveExtra() {
	app.extraOn = false
	app.extraReady = false
	showCtrl(app.extraPanel, false)
}

func countdown(started time.Time) {
	for left := int(diskfilter.ExtraWait / time.Second); left >= 1; left-- {
		lock()
		same := app.extraOn && app.extraStart.Equal(started)
		unlock()
		if !same {
			return
		}
		lock()
		app.extraReady = false
		unlock()
		post(wmTick)
		time.Sleep(time.Second)
	}
	lock()
	same := app.extraOn && app.extraStart.Equal(started)
	if same {
		app.extraReady = diskfilter.WaitDone(started, time.Now())
	}
	unlock()
	if same {
		post(wmTick)
	}
}

func paintCountdown() {
	if !app.extraOn {
		return
	}
	if app.extraReady {
		setText(app.extraCount, "Digite a frase vermelha, exatamente como está.")
		pEnableWindow.Call(app.extraGo, 1)
		return
	}
	left := int(diskfilter.ExtraWait/time.Second) - int(time.Since(app.extraStart)/time.Second)
	if left < 1 {
		left = 1
	}
	setText(app.extraCount, fmt.Sprintf("Espere %d segundos antes de confirmar.", left))
	pEnableWindow.Call(app.extraGo, 0)
}

func confirmExtra() {
	if !app.extraOn || !app.extraReady || !diskfilter.WaitDone(app.extraStart, time.Now()) {
		alert("Espere a contagem terminar.")
		return
	}
	want := diskfilter.ExtraSentence(app.extraDisk.SizeBytes)
	if strings.TrimSpace(windowText(app.extraEdit)) != want {
		alert("Digite exatamente: " + want)
		return
	}
	disk := app.extraDisk
	leaveExtra()
	setBusy(true)
	go install(disk, true)
}

func showCtrl(hwnd uintptr, on bool) {
	cmd := uintptr(0)
	if on {
		cmd = swShow
	}
	pShowWindow.Call(hwnd, cmd)
}

func install(disk diskfilter.Facts, extra bool) {
	defer post(wmIdle)
	setUI("Versão", "Buscando a ISO mais recente…", 0)
	plan, err := loadPlan()
	if err != nil {
		fail(err.Error())
		return
	}
	if err := os.MkdirAll(job.Dir(), 0o700); err != nil {
		fail(err.Error())
		return
	}
	isoPath := filepath.Join(job.Dir(), safeName(plan.FileName))
	statusPath := filepath.Join(job.Dir(), "status.json")
	_ = os.Remove(statusPath)
	setUI(copytext.PhaseDownload, plan.Version+" · "+plan.FileName, 0)
	err = fetch.Download(app.ctx, plan, isoPath, func(done, total int64) {
		setUI(copytext.PhaseDownload, copytext.PhaseDownload, pct(done, total))
	})
	if err != nil {
		fail("Não baixei a ISO: " + err.Error())
		return
	}
	setUI(copytext.PhaseVerifyDownload, copytext.PhaseVerifyDownload, 100)
	task := job.File{
		IsoPath: isoPath, SHA256: plan.SHA256, Size: plan.Size,
		DiskNumber: disk.Number, Model: disk.Model, Serial: disk.Serial,
		Signature: disk.Signature, DiskBytes: disk.SizeBytes, StatusPath: statusPath,
	}
	jobPath := filepath.Join(job.Dir(), "gravar.json")
	if err := job.Write(jobPath, task); err != nil {
		fail(err.Error())
		return
	}
	exe, err := os.Executable()
	if err != nil {
		fail(err.Error())
		return
	}
	setUI("Permissão", "Aceite a permissão de administrador para gravar o disco. Se você recusar, nada é apagado.", 0)
	proc, err := elevate.Start(exe, "--gravar "+quote(jobPath))
	if err != nil {
		if elevate.Cancelled(err) {
			fail("A gravação precisa de permissão de administrador. Nada foi apagado.")
			return
		}
		fail(err.Error())
		return
	}
	defer proc.Close()
	var last job.Status
	for i := 0; i < 6*3600*5; i++ {
		if st, err := job.ReadStatus(statusPath); err == nil {
			last = st
			setUI(phaseLabel(st.Phase), st.Message, st.Percent)
			if st.Phase == job.PhaseDone || st.Phase == job.PhaseError {
				break
			}
		}
		if proc.Exited() {
			if st, err := job.ReadStatus(statusPath); err == nil {
				last = st
			}
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	if last.Phase == job.PhaseDone {
		setUI("Pronto", copytext.FinalMessage, 100)
		alert(copytext.FinalMessage)
		return
	}
	if last.Message != "" {
		fail(last.Message)
		return
	}
	fail("A gravação terminou sem uma resposta. Nada além do que já estava no disco foi confirmado.")
}

func loadPlan() (manifest.Plan, error) {
	url := copytext.ManifestURL
	if v := os.Getenv("YAMIOS_MANIFEST_URL"); strings.TrimSpace(v) != "" {
		url = strings.TrimSpace(v)
	}
	body, err := httpGet(app.ctx, url)
	if err != nil {
		return manifest.Plan{}, fmt.Errorf("não li o manifesto: %w", err)
	}
	return manifest.Parse(body)
}

func fail(message string) {
	setUI("Não foi possível", message, 0)
	alert(message)
}

func phaseLabel(phase string) string {
	switch phase {
	case job.PhaseDownload:
		return copytext.PhaseDownload
	case job.PhaseVerifyDownload:
		return copytext.PhaseVerifyDownload
	case job.PhaseWrite:
		return copytext.PhaseWrite
	case job.PhaseVerifyWrite:
		return copytext.PhaseVerifyWrite
	case job.PhasePartition:
		return copytext.PhasePartition
	case job.PhaseDone:
		return "Pronto"
	case job.PhaseError:
		return "Não foi possível"
	default:
		return "YAMI OS"
	}
}

func setUI(phase, detail string, percent int) {
	lock()
	app.state.phase = phase
	app.state.detail = detail
	app.state.percent = percent
	unlock()
	post(wmState)
}

func setBusy(v bool) {
	lock()
	app.state.busy = v
	unlock()
	en := uintptr(1)
	if v {
		en = 0
	}
	for _, h := range []uintptr{app.goBtn, app.refresh, app.list, app.edit, app.identity, app.check, app.external, app.extraBack} {
		if h != 0 {
			pEnableWindow.Call(h, en)
		}
	}
}

func busy() bool {
	lock()
	defer unlock()
	return app.state.busy
}

func post(msg uintptr) {
	if app.hwnd != 0 {
		pPostMessage.Call(app.hwnd, msg, 0, 0)
	}
}

func send(hwnd, msg uintptr, args ...uintptr) uintptr {
	w, l := uintptr(0), uintptr(0)
	if len(args) > 0 {
		w = args[0]
	}
	if len(args) > 1 {
		l = args[1]
	}
	r, _, _ := pSendMessage.Call(hwnd, msg, w, l)
	return r
}

func addString(list uintptr, text string) {
	p, _ := windows.UTF16PtrFromString(text)
	pSendMessage.Call(list, lbAddString, 0, uintptr(unsafe.Pointer(p)))
}

func setText(hwnd uintptr, text string) {
	p, _ := windows.UTF16PtrFromString(text)
	pSetText.Call(hwnd, uintptr(unsafe.Pointer(p)))
}

func windowText(hwnd uintptr) string {
	buf := make([]uint16, 256)
	n, _, _ := pGetText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func alert(text string) {
	body, _ := windows.UTF16PtrFromString(text)
	title, _ := windows.UTF16PtrFromString("Instalador do YAMI OS")
	pMessageBox.Call(app.hwnd, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), 0x40)
}

func draw(hdc uintptr, text string, rc *rect, flags uintptr) {
	p, _ := windows.UTF16PtrFromString(text)
	pDrawText.Call(hdc, uintptr(unsafe.Pointer(p)), ^uintptr(0), uintptr(unsafe.Pointer(rc)), flags)
}

func mustBrush(hex string) uintptr { return mustBrushRGB(theme.MustBGR(hex)) }

func mustBrushRGB(color uint32) uintptr {
	h, _, _ := pBrush.Call(uintptr(color))
	return h
}

func makeFont(name string, px, weight int) uintptr {
	face, _ := windows.UTF16PtrFromString(name)
	height := uintptr(int32(-px * app.dpi / 96))
	h, _, _ := pCreateFont.Call(height, 0, 0, 0, uintptr(weight), 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(face)))
	return h
}

func pct(done, total int64) int {
	if total <= 0 {
		return 0
	}
	p := int(done * 100 / total)
	if p > 100 {
		return 100
	}
	return p
}

func safeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" || strings.Contains(name, "..") || strings.ContainsAny(name, `/\`) {
		return "yami-os.iso"
	}
	return name
}

func quote(s string) string { return `"` + strings.ReplaceAll(s, `"`, "") + `"` }
