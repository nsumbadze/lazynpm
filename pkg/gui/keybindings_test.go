package gui

import (
	"bytes"
	"testing"

	"github.com/jesseduffield/gocui"
	"github.com/jesseduffield/lazynpm/pkg/commands"
	"github.com/jesseduffield/lazynpm/pkg/config"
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
	testCases := []struct {
		name     string
		focused  bool
		expected string
	}{
		{name: "focused", focused: true, expected: "> 2 Packages"},
		{name: "unfocused", focused: false, expected: "  2 Packages"},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			actual := formatPanelTitle(2, "Packages", testCase.focused)
			if actual != testCase.expected {
				t.Fatalf("formatPanelTitle() = %q, want %q", actual, testCase.expected)
			}
		})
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
		{
			name:     "Given backtab When formatting Then it returns shift-tab",
			key:      gocui.KeyBacktab,
			expected: "shift+tab",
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

func TestBacktabKeyAliases(t *testing.T) {
	if keymap["<backtab>"] != gocui.KeyBacktab {
		t.Fatalf("<backtab> does not map to gocui.KeyBacktab")
	}
	if keymap["<s-tab>"] != gocui.KeyBacktab {
		t.Fatalf("<s-tab> does not map to gocui.KeyBacktab")
	}
}

func TestDefaultBacktabBindingNavigatesToPreviousPanel(t *testing.T) {
	appConfig := commands.NewDummyAppConfig()
	appConfig.UserConfig.SetConfigType("yaml")
	if err := appConfig.UserConfig.ReadConfig(bytes.NewReader(config.GetDefaultConfig())); err != nil {
		t.Fatalf("read default config: %v", err)
	}
	gui := &Gui{Config: appConfig}

	bindings := gui.panelNavigationBindings("deps")

	for _, binding := range bindings {
		if binding.Key == gocui.KeyBacktab {
			if binding.ViewName != "deps" {
				t.Fatalf("backtab binding view = %q, want deps", binding.ViewName)
			}
			if binding.Handler == nil {
				t.Fatal("backtab binding has no handler")
			}
			return
		}
	}
	t.Fatal("default dependency-panel bindings do not include backtab")
}
