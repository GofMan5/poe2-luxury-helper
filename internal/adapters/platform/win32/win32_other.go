//go:build !windows

package win32

import (
	"fmt"
	"os"

	"github.com/gofman5/poe2-luxury-helper/internal/domain"
)

func EnablePerMonitorDPI()                                           {}
func FindOverlayHWND(_ string) uintptr                               { return 0 }
func ApplyOverlayStyles(_ uintptr, _, _ bool)                        {}
func SetWindowBounds(_ uintptr, _ domain.Rect)                       {}
func ShowWindowNoActivate(_ uintptr)                                 {}
func HideWindow(_ uintptr)                                           {}
func CursorPos() (int, int)                                          { return 0, 0 }
func PrimaryScreenSize() (int, int)                                  { return 1920, 1080 }
func DetectPoE2Window() domain.GameWindowState                       { return domain.GameWindowState{} }
func AutoDetectClientLog(_ string) string                            { return "" }
func OpenURL(_ string) error                                         { return fmt.Errorf("OpenURL unsupported on this OS") }
func SendSingleCopyShortcut(_ bool) error                            { return fmt.Errorf("SendInput unsupported on this OS") }
func OpenSharedRead(path string) (*os.File, error)                   { return os.Open(path) }
