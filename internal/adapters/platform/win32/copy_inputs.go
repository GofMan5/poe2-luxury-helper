package win32

// KeyEventSpec describes a single virtual-key press or release independent of OS structs.
type KeyEventSpec struct {
	VK    uint16
	KeyUp bool
}

const (
	// VirtualKeyLButton is Windows VK_LBUTTON (left mouse button).
	VirtualKeyLButton uint16 = 0x01
	// VirtualKeyControl is Windows VK_CONTROL.
	VirtualKeyControl uint16 = 0x11
	// VirtualKeyMenu is Windows VK_MENU (Alt).
	VirtualKeyMenu uint16 = 0x12
	// VirtualKeyShift is Windows VK_SHIFT.
	VirtualKeyShift uint16 = 0x10
	// VirtualKeyC is Windows 'C'.
	VirtualKeyC uint16 = 0x43
	// VirtualKeyW is Windows 'W'.
	VirtualKeyW uint16 = 0x57
	// VirtualKeyA is Windows 'A'.
	VirtualKeyA uint16 = 0x41
	// VirtualKeyS is Windows 'S'.
	VirtualKeyS uint16 = 0x53
	// VirtualKeyD is Windows 'D'.
	VirtualKeyD uint16 = 0x44
)

// BuildCopySequence constructs the minimal 1-shot Ctrl+C / Ctrl+Alt+C event list
// WITHOUT releasing modifiers that the user is already physically holding down.
// That prevents modifier desync in PoE2 (e.g. turning held Ctrl+Alt+D into bare D movement).
func BuildCopySequence(advanced, ctrlHeld, altHeld bool) []KeyEventSpec {
	seq := make([]KeyEventSpec, 0, 6)
	needCtrl := !ctrlHeld
	needAlt := advanced && !altHeld

	if needCtrl {
		seq = append(seq, KeyEventSpec{VK: VirtualKeyControl})
	}
	if needAlt {
		seq = append(seq, KeyEventSpec{VK: VirtualKeyMenu})
	}
	seq = append(seq,
		KeyEventSpec{VK: VirtualKeyC},
		KeyEventSpec{VK: VirtualKeyC, KeyUp: true},
	)
	if needAlt {
		seq = append(seq, KeyEventSpec{VK: VirtualKeyMenu, KeyUp: true})
	}
	if needCtrl {
		seq = append(seq, KeyEventSpec{VK: VirtualKeyControl, KeyUp: true})
	}
	return seq
}

// OverlayWindowBounds computes non-fullscreen overlay bounds (Height = monitorH - 1).
// Leaving 1 pixel off the bottom prevents Windows DWM from promoting a transparent OpenGL
// window into exclusive flip mode (which causes black-screen flicker and hides the taskbar).
func OverlayWindowBounds(screenW, screenH int) (w, h int) {
	if screenW <= 0 {
		screenW = 1920
	}
	if screenH <= 0 {
		screenH = 1080
	}
	if screenH > 1 {
		screenH--
	}
	return screenW, screenH
}
