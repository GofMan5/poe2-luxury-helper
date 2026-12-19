package win32

import (
	"reflect"
	"testing"
)

func TestBuildCopySequence(t *testing.T) {
	tests := []struct {
		name     string
		advanced bool
		ctrlHeld bool
		altHeld  bool
		want     []KeyEventSpec
	}{
		{
			name:     "advanced none held",
			advanced: true,
			want: []KeyEventSpec{
				{VK: VirtualKeyControl},
				{VK: VirtualKeyMenu},
				{VK: VirtualKeyC},
				{VK: VirtualKeyC, KeyUp: true},
				{VK: VirtualKeyMenu, KeyUp: true},
				{VK: VirtualKeyControl, KeyUp: true},
			},
		},
		{
			name:     "advanced both held (Ctrl+Alt+D case — must NOT release Ctrl/Alt)",
			advanced: true,
			ctrlHeld: true,
			altHeld:  true,
			want: []KeyEventSpec{
				{VK: VirtualKeyC},
				{VK: VirtualKeyC, KeyUp: true},
			},
		},
		{
			name:     "advanced only ctrl held (Ctrl+D case)",
			advanced: true,
			ctrlHeld: true,
			altHeld:  false,
			want: []KeyEventSpec{
				{VK: VirtualKeyMenu},
				{VK: VirtualKeyC},
				{VK: VirtualKeyC, KeyUp: true},
				{VK: VirtualKeyMenu, KeyUp: true},
			},
		},
		{
			name:     "plain ctrl+c with ctrl held",
			advanced: false,
			ctrlHeld: true,
			want: []KeyEventSpec{
				{VK: VirtualKeyC},
				{VK: VirtualKeyC, KeyUp: true},
			},
		},
		{
			name:     "plain ctrl+c none held",
			advanced: false,
			want: []KeyEventSpec{
				{VK: VirtualKeyControl},
				{VK: VirtualKeyC},
				{VK: VirtualKeyC, KeyUp: true},
				{VK: VirtualKeyControl, KeyUp: true},
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := BuildCopySequence(tc.advanced, tc.ctrlHeld, tc.altHeld)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestOverlayWindowBounds(t *testing.T) {
	w, h := OverlayWindowBounds(2560, 1080)
	if w != 2560 || h != 1079 {
		t.Fatalf("got (%d,%d), want (2560,1079)", w, h)
	}
	w2, h2 := OverlayWindowBounds(0, -10)
	if w2 != 1920 || h2 != 1079 {
		t.Fatalf("got (%d,%d), want (1920,1079)", w2, h2)
	}
}
