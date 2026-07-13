package gui

import (
	"testing"

	"github.com/jesseduffield/gocui"
)

func TestOptionsMapToString(t *testing.T) {
	gui := &Gui{}

	actual := gui.optionsMapToString(map[string]string{
		"j/k": "navigate",
		"?":   "menu",
	})
	expected := "[?] menu  •  [j/k] navigate"

	if actual != expected {
		t.Fatalf("optionsMapToString() = %q, want %q", actual, expected)
	}
}

func TestFormatPanelTitle(t *testing.T) {
	actual := formatPanelTitle(2, "Packages")
	expected := "2 Packages"

	if actual != expected {
		t.Fatalf("formatPanelTitle() = %q, want %q", actual, expected)
	}
}

func TestGetKeyDisplay(t *testing.T) {
	testCases := []struct {
		name     string
		key      interface{}
		expected string
	}{
		{
			name:     "Given a rune keybinding When formatting Then it returns the rune as text",
			key:      rune('q'),
			expected: "q",
		},
		{
			name:     "Given a known gocui key When formatting Then it returns the mapped display name",
			key:      gocui.KeyCtrlA,
			expected: "ctrl+a",
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			actual := GetKeyDisplay(testCase.key)
			if actual != testCase.expected {
				t.Fatalf("GetKeyDisplay(%v) = %q, want %q", testCase.key, actual, testCase.expected)
			}
		})
	}
}
