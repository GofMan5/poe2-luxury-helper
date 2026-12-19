//go:build windows

// Package win32 provides thin, safe Win32 window interop for transparent click-through
// overlays, foreground PoE2 detection, Per-Monitor DPI v2, and single-action hotkey helpers.
// It NEVER reads/writes game memory, injects DLLs, or hooks DirectX/keyboard pipelines.
package win32

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

const (
	gwlStyle   = ^uintptr(15) // -16
	gwlExStyle = ^uintptr(19) // -20

	wsPopup = 0x80000000

	wsExTopmost     = 0x00000008
	wsExTransparent = 0x00000020
	wsExToolWindow  = 0x00000080
	wsExAppWindow   = 0x00040000
	wsExLayered     = 0x00080000
	wsExNoActivate  = 0x08000000

	swHide         = 0
	swShowNoActive = 4

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
	swpAsyncPos     = 0x4000

	hwndTopmost   = ^uintptr(0) // -1
	hwndNoTopmost = ^uintptr(1) // -2

	inputKeyboard    = 1
	keyeventfKeyUp   = 0x0002
	dpiPerMonitorV2  = ^uintptr(3) // -4
	smCxScreen       = 0
	smCyScreen       = 1
	processQueryInfo = 0x1000 // PROCESS_QUERY_LIMITED_INFORMATION
	mapVkToVsc       = 0
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procFindWindowW                = user32.NewProc("FindWindowW")
	procEnumWindows                = user32.NewProc("EnumWindows")
	procGetForegroundWindow        = user32.NewProc("GetForegroundWindow")
	procGetWindowTextW             = user32.NewProc("GetWindowTextW")
	procGetWindowRect              = user32.NewProc("GetWindowRect")
	procGetClientRect              = user32.NewProc("GetClientRect")
	procClientToScreen             = user32.NewProc("ClientToScreen")
	procIsIconic                   = user32.NewProc("IsIconic")
	procGetWindowLongPtrW          = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW          = user32.NewProc("SetWindowLongPtrW")
	procSetWindowPos               = user32.NewProc("SetWindowPos")
	procShowWindowAsync            = user32.NewProc("ShowWindowAsync")
	procGetCursorPos               = user32.NewProc("GetCursorPos")
	procGetSystemMetrics           = user32.NewProc("GetSystemMetrics")
	procSetProcessDpiAwarenessCtx  = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetDpiForWindow            = user32.NewProc("GetDpiForWindow")
	procGetWindowThreadProcessId   = user32.NewProc("GetWindowThreadProcessId")
	procSendInput                  = user32.NewProc("SendInput")
	procGetAsyncKeyState           = user32.NewProc("GetAsyncKeyState")
	procMapVirtualKeyW             = user32.NewProc("MapVirtualKeyW")
	procShellExecuteW              = shell32.NewProc("ShellExecuteW")
	procQueryFullProcessImageNameW = kernel32.NewProc("QueryFullProcessImageNameW")
)

type winRect struct {
	Left, Top, Right, Bottom int32
}

type winPoint struct {
	X, Y int32
}

type keyboardInput struct {
	Type uint32
	_    uint32
	Vk   uint16
	Scan uint16
	Flag uint32
	Time uint32
	_    uint32
	Info uintptr
	_    uint64
}

// AcquireSingleInstance creates a named per-user mutex so duplicate overlay processes
// never fight for hotkeys or window handles. Returns (release, acquired).
func AcquireSingleInstance(name string) (func(), bool) {
	p, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return func() {}, true
	}
	h, err := windows.CreateMutex(nil, false, p)
	if err != nil {
		if err == windows.ERROR_ALREADY_EXISTS {
			if h != 0 {
				_ = windows.CloseHandle(h)
			}
			return func() {}, false
		}
		return func() {}, true
	}
	return func() {
		_ = windows.CloseHandle(h)
	}, true
}

// EnablePerMonitorDPI enables Per-Monitor DPI Awareness v2 before creating windows.
func EnablePerMonitorDPI() {
	if procSetProcessDpiAwarenessCtx.Find() == nil {
		_, _, _ = procSetProcessDpiAwarenessCtx.Call(dpiPerMonitorV2)
	}
}

// FindOverlayHWND locates our OWN overlay window (scoped to current PID) by title.
func FindOverlayHWND(title string) uintptr {
	selfPID := uint32(os.Getpid())
	var found uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, _ uintptr) uintptr {
		var pid uint32
		_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
		if pid != selfPID {
			return 1
		}
		var buf [256]uint16
		n, _, _ := procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
		if n > 0 && syscall.UTF16ToString(buf[:n]) == title {
			found = hwnd
			return 0
		}
		return 1
	})
	_, _, _ = procEnumWindows.Call(cb, 0)
	return found
}

// ApplyNoActivateStyles marks an Ebitengine overlay HWND as topmost, tool-window (hidden from
// Alt+Tab/taskbar), non-activating, and layered using SWP_ASYNCWINDOWPOS so it never deadlocks GLFW.
func ApplyNoActivateStyles(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	ex, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	ex |= wsExTopmost | wsExToolWindow | wsExNoActivate | wsExLayered | wsExTransparent
	ex &^= wsExAppWindow
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, gwlExStyle, ex)
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0,
		swpNoMove|swpNoSize|swpNoActivate|swpFrameChanged|swpAsyncPos)
}

// EnsureOverlayStyles re-applies required styles only if a flag drifted (cheap read-only check).
func EnsureOverlayStyles(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	ex, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	want := uintptr(wsExToolWindow | wsExNoActivate | wsExLayered)
	if (ex&want) != want || (ex&wsExAppWindow) != 0 {
		ex |= want
		ex &^= wsExAppWindow
		_, _, _ = procSetWindowLongPtrW.Call(hwnd, gwlExStyle, ex)
	}
}

// SetClickThrough toggles ONLY WS_EX_TRANSPARENT while ALWAYS keeping WS_EX_LAYERED,
// WS_EX_NOACTIVATE, and WS_EX_TOOLWINDOW intact. This avoids GLFW's bug where calling
// SetWindowMousePassthrough(false) strips WS_EX_LAYERED and turns the entire screen black.
func SetClickThrough(hwnd uintptr, enabled bool) {
	if hwnd == 0 {
		return
	}
	ex, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	next := ex | wsExLayered | wsExToolWindow | wsExNoActivate
	next &^= wsExAppWindow
	if enabled {
		next |= wsExTransparent
	} else {
		next &^= wsExTransparent
	}
	if next != ex {
		_, _, _ = procSetWindowLongPtrW.Call(hwnd, gwlExStyle, next)
		// Flush Windows hit-test cache asynchronously (never blocks GLFW).
		_, _, _ = procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0,
			swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|swpFrameChanged|swpAsyncPos)
	}
}

// SetTopmost toggles HWND_TOPMOST asynchronously without activating or stealing focus.
func SetTopmost(hwnd uintptr, topmost bool) {
	if hwnd == 0 {
		return
	}
	insertAfter := hwndNoTopmost
	if topmost {
		insertAfter = hwndTopmost
	}
	_, _, _ = procSetWindowPos.Call(hwnd, insertAfter, 0, 0, 0, 0,
		swpNoMove|swpNoSize|swpNoActivate|swpAsyncPos)
}

// SetWindowBounds moves/resizes the overlay window asynchronously without activating it.
func SetWindowBounds(hwnd uintptr, r domain.Rect) {
	if hwnd == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost,
		uintptr(r.X), uintptr(r.Y), uintptr(r.W), uintptr(r.H),
		swpNoActivate|swpNoZOrder|swpAsyncPos)
}

// ShowWindowNoActivate displays the overlay asynchronously without stealing focus from PoE2.
func ShowWindowNoActivate(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	_, _, _ = procShowWindowAsync.Call(hwnd, swShowNoActive)
	SetTopmost(hwnd, true)
}

// HideWindow demotes from topmost and hides the overlay asynchronously so DWM skips
// compositing it and the Windows taskbar / Alt+Tab are never obstructed.
func HideWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	SetTopmost(hwnd, false)
	_, _, _ = procShowWindowAsync.Call(hwnd, swHide)
}

// CursorPos returns the current screen cursor position in physical pixels.
func CursorPos() (int, int) {
	var pt winPoint
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if r == 0 {
		return 0, 0
	}
	return int(pt.X), int(pt.Y)
}

// PrimaryScreenSize returns the primary monitor dimensions in physical pixels.
func PrimaryScreenSize() (int, int) {
	w, _, _ := procGetSystemMetrics.Call(smCxScreen)
	h, _, _ := procGetSystemMetrics.Call(smCyScreen)
	return int(w), int(h)
}

// IsKeyDown reports whether a virtual key is currently physically pressed (read-only).
func IsKeyDown(vk uint16) bool {
	r, _, _ := procGetAsyncKeyState.Call(uintptr(vk))
	return (uint16(r) & 0x8000) != 0
}

// WaitKeysUp polls read-only GetAsyncKeyState until all listed virtual keys are released
// or timeout expires. Returns true if all keys were released in time.
func WaitKeysUp(vks []uint16, timeout time.Duration) bool {
	if len(vks) == 0 {
		return true
	}
	deadline := time.Now().Add(timeout)
	for {
		allUp := true
		for _, vk := range vks {
			if IsKeyDown(vk) {
				allUp = false
				break
			}
		}
		if allUp {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(8 * time.Millisecond)
	}
}

// IsPoE2Foreground is a fast check for whether Path of Exile 2 owns foreground focus.
func IsPoE2Foreground() bool {
	hwnd := findPoE2HWND()
	if hwnd == 0 {
		return false
	}
	iconic, _, _ := procIsIconic.Call(hwnd)
	if iconic != 0 {
		return false
	}
	fg, _, _ := procGetForegroundWindow.Call()
	return fg == hwnd
}

// DetectPoE2Window checks if Path of Exile 2 is running and currently foreground.
func DetectPoE2Window() domain.GameWindowState {
	hwnd := findPoE2HWND()
	if hwnd == 0 {
		return domain.GameWindowState{}
	}

	fg, _, _ := procGetForegroundWindow.Call()
	iconic, _, _ := procIsIconic.Call(hwnd)

	var cr winRect
	_, _, _ = procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&cr)))
	pt := winPoint{X: cr.Left, Y: cr.Top}
	_, _, _ = procClientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&pt)))

	var wr winRect
	_, _, _ = procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&wr)))

	style, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlStyle)
	sw, sh := PrimaryScreenSize()
	isPopup := (style & wsPopup) != 0
	coversScreen := int(wr.Right-wr.Left) >= sw && int(wr.Bottom-wr.Top) >= sh

	dpi := float64(96)
	if procGetDpiForWindow.Find() == nil {
		if v, _, _ := procGetDpiForWindow.Call(hwnd); v > 0 {
			dpi = float64(v)
		}
	}

	var buf [256]uint16
	_, _, _ = procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))

	return domain.GameWindowState{
		Found:               true,
		Foreground:          fg == hwnd && iconic == 0,
		Minimized:           iconic != 0,
		ExclusiveFullscreen: coversScreen && !isPopup,
		ClientRect: domain.Rect{
			X: int(pt.X),
			Y: int(pt.Y),
			W: int(cr.Right - cr.Left),
			H: int(cr.Bottom - cr.Top),
		},
		DPIScale:       dpi / 96.0,
		Title:          syscall.UTF16ToString(buf[:]),
		ExecutablePath: processImagePath(hwnd),
	}
}

func findPoE2HWND() uintptr {
	cls, _ := windows.UTF16PtrFromString("POEWindowClass")
	title, _ := windows.UTF16PtrFromString("Path of Exile 2")
	if hwnd, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(title))); hwnd != 0 {
		return hwnd
	}
	if hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(title))); hwnd != 0 {
		return hwnd
	}
	return 0
}

func processImagePath(hwnd uintptr) string {
	var pid uint32
	_, _, _ = procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return ""
	}
	h, err := windows.OpenProcess(processQueryInfo, false, pid)
	if err != nil {
		return ""
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var buf [windows.MAX_PATH]uint16
	sz := uint32(len(buf))
	r, _, _ := procQueryFullProcessImageNameW.Call(uintptr(h), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&sz)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf[:sz])
}

// AutoDetectClientLog finds PoE2's Client.txt from the running process or common install paths.
func AutoDetectClientLog(exePath string) string {
	if exePath != "" {
		cand := filepath.Join(filepath.Dir(exePath), "logs", "Client.txt")
		if _, err := os.Stat(cand); err == nil {
			return cand
		}
	}
	candidates := []string{
		`C:\Program Files (x86)\Steam\steamapps\common\Path of Exile 2\logs\Client.txt`,
		`C:\Program Files\Grinding Gear Games\Path of Exile 2\logs\Client.txt`,
		`C:\Program Files (x86)\Grinding Gear Games\Path of Exile 2\logs\Client.txt`,
	}
	for _, c := range candidates {
		if _, err := os.Stat(c); err == nil {
			return c
		}
	}
	vdf := `C:\Program Files (x86)\Steam\steamapps\libraryfolders.vdf`
	if data, err := os.ReadFile(vdf); err == nil {
		for line := range strings.SplitSeq(string(data), "\n") {
			if strings.Contains(line, `"path"`) {
				parts := strings.Split(line, `"`)
				if len(parts) >= 4 {
					lib := strings.ReplaceAll(parts[3], `\\`, `\`)
					cand := filepath.Join(lib, "steamapps", "common", "Path of Exile 2", "logs", "Client.txt")
					if _, err := os.Stat(cand); err == nil {
						return cand
					}
				}
			}
		}
	}
	return ""
}

// OpenURL launches a URL in the user's default browser without blocking the overlay.
func OpenURL(rawURL string) error {
	if !strings.HasPrefix(rawURL, "https://") && !strings.HasPrefix(rawURL, "http://") {
		return fmt.Errorf("refusing to open non-http url: %q", rawURL)
	}
	verb, _ := windows.UTF16PtrFromString("open")
	u, err := windows.UTF16PtrFromString(rawURL)
	if err != nil {
		return err
	}
	r, _, callErr := procShellExecuteW.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(u)), 0, 0, 1)
	if r <= 32 {
		return fmt.Errorf("ShellExecuteW failed: %v", callErr)
	}
	return nil
}

// SendSingleCopyShortcut emits a single Ctrl+C / Ctrl+Alt+C keypress ONLY in direct response
// to an explicit user-triggered Price Check hotkey (see docs/poe2/tos-compliance.md).
// It inspects physically held modifiers via GetAsyncKeyState and avoids releasing them so
// PoE2 WASD movement (e.g. from Ctrl+Alt+D) never gets stuck receiving bare D/W presses.
func SendSingleCopyShortcut(advanced bool) error {
	// Wait briefly if the user is still holding a letter key from the trigger chord
	// (e.g. D/W in Ctrl+Alt+D / Alt+W) so we don't collide with movement keys.
	WaitKeysUp([]uint16{VirtualKeyW, VirtualKeyA, VirtualKeyS, VirtualKeyD}, 140*time.Millisecond)

	ctrlHeld := IsKeyDown(VirtualKeyControl)
	altHeld := IsKeyDown(VirtualKeyMenu)
	specs := BuildCopySequence(advanced, ctrlHeld, altHeld)

	// Send staged events with short gaps so DirectX/PoE2 reliably registers Ctrl+Alt+C.
	for i, s := range specs {
		scan, _, _ := procMapVirtualKeyW.Call(uintptr(s.VK), mapVkToVsc)
		var flag uint32
		if s.KeyUp {
			flag = keyeventfKeyUp
		}
		ev := keyboardInput{
			Type: inputKeyboard,
			Vk:   s.VK,
			Scan: uint16(scan),
			Flag: flag,
		}
		sent, _, err := procSendInput.Call(
			1,
			uintptr(unsafe.Pointer(&ev)),
			unsafe.Sizeof(ev),
		)
		if sent != 1 {
			return fmt.Errorf("SendInput failed at step %d: %w", i, err)
		}
		if i < len(specs)-1 {
			time.Sleep(12 * time.Millisecond)
		}
	}
	return nil
}

// OpenSharedRead opens a log file on Windows with FILE_SHARE_READ|WRITE|DELETE
// so we never interfere with PoE2 writing or rotating Client.txt.
func OpenSharedRead(path string) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(
		p,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("open shared read %s: %w", path, err)
	}
	return os.NewFile(uintptr(h), path), nil
}
