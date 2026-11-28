//go:build windows

package main

import (
	"fmt"
	"math/rand"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

	pRegisterClassEx   = user32.NewProc("RegisterClassExW")
	pCreateWindowEx    = user32.NewProc("CreateWindowExW")
	pDefWindowProc     = user32.NewProc("DefWindowProcW")
	pGetMessage        = user32.NewProc("GetMessageW")
	pTranslateMessage  = user32.NewProc("TranslateMessage")
	pDispatchMessage   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage   = user32.NewProc("PostQuitMessage")
	pShowWindow        = user32.NewProc("ShowWindow")
	pUpdateWindow      = user32.NewProc("UpdateWindow")
	pSetTimer          = user32.NewProc("SetTimer")
	pKillTimer         = user32.NewProc("KillTimer")
	pSendMessage       = user32.NewProc("SendMessageW")
	pGetWindowText     = user32.NewProc("GetWindowTextW")
	pSetWindowText     = user32.NewProc("SetWindowTextW")
	pEnableWindow      = user32.NewProc("EnableWindow")
	pSetWindowPos      = user32.NewProc("SetWindowPos")
	pLoadCursor        = user32.NewProc("LoadCursorW")
	pMouseEvent        = user32.NewProc("mouse_event")
	pKeybdEvent        = user32.NewProc("keybd_event")
	pGetModuleHandle   = kernel32.NewProc("GetModuleHandleW")
	pSetExecutionState = kernel32.NewProc("SetThreadExecutionState")
	pGetStockObject    = gdi32.NewProc("GetStockObject")
)

const (
	wsCaption     = 0x00C00000
	wsSysMenu     = 0x00080000
	wsMinimizeBox = 0x00020000
	wsVisible     = 0x10000000
	wsChild       = 0x40000000
	wsTabStop     = 0x00010000
	wsBorder      = 0x00800000
	bsAutoCheck   = 0x00000003
	esNumber      = 0x2000
	esCenter      = 0x0001

	wmDestroy    = 0x0002
	wmCommand    = 0x0111
	wmTimer      = 0x0113
	wmSetFont    = 0x0030
	bmGetCheck   = 0x00F0
	bmSetCheck   = 0x00F1
	colorBtnFace = 15
	idcArrow     = 32512
	swShow       = 5

	idStart = 1
	idTop   = 2
	idKey   = 3

	esContinuous      = 0x80000000
	esSystemRequired  = 0x00000001
	esDisplayRequired = 0x00000002
)

type wndClassEx struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type point struct{ x, y int32 }
type msg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      point
}

var (
	hMain, hEdit, hBtn, hStatus, hChkTop, hChkKey uintptr
	running                                       bool
	moves                                         int
)

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func setText(h uintptr, s string) { pSetWindowText.Call(h, uintptr(unsafe.Pointer(u16(s)))) }

func getText(h uintptr) string {
	buf := make([]uint16, 64)
	pGetWindowText.Call(h, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return syscall.UTF16ToString(buf)
}

func child(class, text string, style uint32, x, y, w, h int, id int, hInst uintptr) uintptr {
	r, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(u16(class))), uintptr(unsafe.Pointer(u16(text))),
		uintptr(style|wsChild|wsVisible), uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		hMain, uintptr(id), hInst, 0)
	font, _, _ := pGetStockObject.Call(17) // DEFAULT_GUI_FONT
	pSendMessage.Call(r, wmSetFont, font, 1)
	return r
}

func mouseMove(dx, dy int) {
	pMouseEvent.Call(0x0001, uintptr(uint32(int32(dx))), uintptr(uint32(int32(dy))), 0, 0)
}

func jiggle() {
	dx := rand.Intn(6) + 3
	dy := rand.Intn(9) - 4
	mouseMove(dx, dy)
	time.Sleep(80 * time.Millisecond)
	mouseMove(-dx, -dy)
	if r, _, _ := pSendMessage.Call(hChkKey, bmGetCheck, 0, 0); r == 1 {
		pKeybdEvent.Call(0x7E, 0, 0, 0) // F15 down
		pKeybdEvent.Call(0x7E, 0, 2, 0) // F15 up
	}
	moves++
	setText(hStatus, fmt.Sprintf("Running - last move %s (total %d)", time.Now().Format("15:04:05"), moves))
}

func start() {
	secs, err := strconv.Atoi(strings.TrimSpace(getText(hEdit)))
	if err != nil || secs < 5 {
		secs = 30
	}
	if secs > 600 {
		secs = 600
	}
	setText(hEdit, strconv.Itoa(secs))
	pSetTimer.Call(hMain, 1, uintptr(secs*1000), 0)
	pSetExecutionState.Call(uintptr(esContinuous | esSystemRequired | esDisplayRequired))
	running = true
	setText(hBtn, "Stop")
	pEnableWindow.Call(hEdit, 0)
	jiggle()
}

func stop() {
	pKillTimer.Call(hMain, 1)
	pSetExecutionState.Call(uintptr(esContinuous))
	running = false
	setText(hBtn, "Start")
	pEnableWindow.Call(hEdit, 1)
	setText(hStatus, "Stopped")
}

func wndProc(hwnd, m, wp, lp uintptr) uintptr {
	switch uint32(m) {
	case wmCommand:
		switch wp & 0xFFFF {
		case idStart:
			if running {
				stop()
			} else {
				start()
			}
		case idTop:
			r, _, _ := pSendMessage.Call(hChkTop, bmGetCheck, 0, 0)
			after := ^uintptr(0) // HWND_TOPMOST (-1)
			if r != 1 {
				after = ^uintptr(1) // HWND_NOTOPMOST (-2)
			}
			pSetWindowPos.Call(hwnd, after, 0, 0, 0, 0, 0x0003) // NOMOVE|NOSIZE
		}
		return 0
	case wmTimer:
		if running {
			jiggle()
		}
		return 0
	case wmDestroy:
		pKillTimer.Call(hwnd, 1)
		pSetExecutionState.Call(uintptr(esContinuous))
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(hwnd, m, wp, lp)
	return r
}

func main() {
	runtime.LockOSThread()
	rand.Seed(time.Now().UnixNano())

	hInst, _, _ := pGetModuleHandle.Call(0)
	cursor, _, _ := pLoadCursor.Call(0, idcArrow)
	className := u16("RDPKeepAliveWnd")

	wc := wndClassEx{
		lpfnWndProc:   syscall.NewCallback(wndProc),
		hInstance:     hInst,
		hCursor:       cursor,
		hbrBackground: colorBtnFace + 1,
		lpszClassName: className,
	}
	wc.cbSize = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))

	hMain, _, _ = pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(u16("RDP Keep Alive"))),
		uintptr(wsCaption|wsSysMenu|wsMinimizeBox|wsVisible),
		300, 200, 330, 230, 0, 0, hInst, 0)

	child("STATIC", "Move mouse every (seconds):", 0, 15, 20, 170, 20, 0, hInst)
	hEdit = child("EDIT", "30", wsBorder|wsTabStop|esNumber|esCenter, 195, 17, 60, 22, 0, hInst)
	hChkKey = child("BUTTON", "Also tap F15 key (invisible, extra activity)", wsTabStop|bsAutoCheck, 15, 55, 290, 20, idKey, hInst)
	pSendMessage.Call(hChkKey, bmSetCheck, 1, 0)
	hChkTop = child("BUTTON", "Keep this window on top", wsTabStop|bsAutoCheck, 15, 80, 290, 20, idTop, hInst)
	hBtn = child("BUTTON", "Start", wsTabStop, 15, 112, 285, 36, idStart, hInst)
	hStatus = child("STATIC", "Stopped", 0, 15, 160, 290, 20, 0, hInst)

	pShowWindow.Call(hMain, swShow)
	pUpdateWindow.Call(hMain)

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}
