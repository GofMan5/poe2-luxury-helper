//go:build windows

// Package win32 provides thin, safe Win32 window interop for transparent click-through
// overlays, foreground PoE2 detection, Per-Monitor DPI v2, and single-action hotkey helpers.
// It NEVER reads/writes game memory, injects DLLs, or hooks DirectX.
package win32

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

const (
	gwlStyle   = ^uintptr(15) // -16
	gwlExStyle = ^uintptr(19) // -20

	wsPopup = 0x80000000

	wsExTopmost    = 0x00000008
	wsExToolWindow = 0x00000080
	wsExAppWindow  = 0x00040000
	wsExNoActivate = 0x08000000

	swHide         = 0
	swShowNoActive = 4

	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoActivate   = 0x0010
	swpFrameChanged = 0x0020
	swpAsyncPos     = 0x4000

	hwndTopmost = ^uintptr(0) // -1

	inputKeyboard    = 1
	keyeventfKeyUp   = 0x0002
	vkControl        = 0x11
	vkMenu           = 0x12 // Alt
	vkC              = 0x43
	dpiPerMonitorV2  = ^uintptr(3) // -4
	smCxScreen       = 0
	smCyScreen       = 1
	processQueryInfo = 0x1000 // PROCESS_QUERY_LIMITED_INFORMATION
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procFindWindowW                = user32.NewProc("FindWindowW")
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

// EnablePerMonitorDPI enables Per-Monitor DPI Awareness v2 before creating windows.
func EnablePerMonitorDPI() {
	if procSetProcessDpiAwarenessCtx.Find() == nil {
		_, _, _ = procSetProcessDpiAwarenessCtx.Call(dpiPerMonitorV2)
	}
}

// FindOverlayHWND locates our own overlay window by title.
func FindOverlayHWND(title string) uintptr {
	t, err := windows.UTF16PtrFromString(title)
	if err != nil {
		return 0
	}
	hwnd, _, _ := procFindWindowW.Call(0, uintptr(unsafe.Pointer(t)))
	return hwnd
}

// ApplyNoActivateStyles marks an Ebitengine overlay HWND as topmost, tool-window (hidden from
// Alt+Tab/taskbar), and non-activating using SWP_ASYNCWINDOWPOS so it never deadlocks GLFW.
// Ebitengine itself owns WS_EX_LAYERED and WS_EX_TRANSPARENT via SetWindowMousePassthrough.
func ApplyNoActivateStyles(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	ex, _, _ := procGetWindowLongPtrW.Call(hwnd, gwlExStyle)
	ex |= wsExTopmost | wsExToolWindow | wsExNoActivate
	ex &^= wsExAppWindow
	_, _, _ = procSetWindowLongPtrW.Call(hwnd, gwlExStyle, ex)
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost, 0, 0, 0, 0,
		swpNoMove|swpNoSize|swpNoActivate|swpFrameChanged|swpAsyncPos)
}

// SetWindowBounds moves/resizes the overlay window asynchronously without activating it.
func SetWindowBounds(hwnd uintptr, r domain.Rect) {
	if hwnd == 0 || r.W <= 0 || r.H <= 0 {
		return
	}
	_, _, _ = procSetWindowPos.Call(hwnd, hwndTopmost,
		uintptr(r.X), uintptr(r.Y), uintptr(r.W), uintptr(r.H),
		swpNoActivate|swpAsyncPos)
}

// ShowWindowNoActivate displays the overlay asynchronously without stealing focus from PoE2.
func ShowWindowNoActivate(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	_, _, _ = procShowWindowAsync.Call(hwnd, swShowNoActive)
}

// HideWindow hides the overlay window asynchronously so DWM skips compositing it.
func HideWindow(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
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
		Foreground:          fg == hwnd,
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

// SendSingleCopyShortcut emits a single Ctrl+Alt+C keypress ONLY in direct response
// to an explicit user-triggered Price Check hotkey (see docs/poe2/tos-compliance.md).
func SendSingleCopyShortcut(advanced bool) error {
	var inputs []keyboardInput
	inputs = append(inputs, keyboardInput{Type: inputKeyboard, Vk: vkControl})
	if advanced {
		inputs = append(inputs, keyboardInput{Type: inputKeyboard, Vk: vkMenu})
	}
	inputs = append(inputs,
		keyboardInput{Type: inputKeyboard, Vk: vkC},
		keyboardInput{Type: inputKeyboard, Vk: vkC, Flag: keyeventfKeyUp},
	)
	if advanced {
		inputs = append(inputs, keyboardInput{Type: inputKeyboard, Vk: vkMenu, Flag: keyeventfKeyUp})
	}
	inputs = append(inputs, keyboardInput{Type: inputKeyboard, Vk: vkControl, Flag: keyeventfKeyUp})

	sent, _, err := procSendInput.Call(
		uintptr(len(inputs)),
		uintptr(unsafe.Pointer(&inputs[0])),
		unsafe.Sizeof(inputs[0]),
	)
	if sent != uintptr(len(inputs)) {
		return fmt.Errorf("SendInput incomplete (%d/%d): %w", sent, len(inputs), err)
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
