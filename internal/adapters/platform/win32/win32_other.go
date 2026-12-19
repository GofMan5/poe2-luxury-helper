//go:build !windows

package win32

import (
	"fmt"
	"os"
	"time"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

func AcquireSingleInstance(_ string) (func(), bool) { return func() {}, true }
func EnablePerMonitorDPI()                          {}
func FindOverlayHWND(_ string) uintptr              { return 0 }
func ApplyNoActivateStyles(_ uintptr)               {}
func EnsureOverlayStyles(_ uintptr)                 {}
func SetClickThrough(_ uintptr, _ bool)             {}
func SetTopmost(_ uintptr, _ bool)                  {}
func SetWindowBounds(_ uintptr, _ domain.Rect)      {}
func ShowWindowNoActivate(_ uintptr)                {}
func HideWindow(_ uintptr)                          {}
func CursorPos() (int, int)                         { return 0, 0 }
func PrimaryScreenSize() (int, int)                 { return 1920, 1080 }
func IsKeyDown(_ uint16) bool                       { return false }
func WaitKeysUp(_ []uint16, _ time.Duration) bool   { return true }
func IsPoE2Foreground() bool                        { return false }
func DetectPoE2Window() domain.GameWindowState      { return domain.GameWindowState{} }
func AutoDetectClientLog(_ string) string           { return "" }
func OpenURL(_ string) error                        { return fmt.Errorf("OpenURL unsupported on this OS") }
func SendSingleCopyShortcut(_ bool) error           { return fmt.Errorf("SendInput unsupported on this OS") }
func OpenSharedRead(path string) (*os.File, error)  { return os.Open(path) }
