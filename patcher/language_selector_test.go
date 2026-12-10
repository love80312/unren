package patcher

import (
	"strings"
	"testing"

	"github.com/unren/unren-go/files"
)

func TestLanguageSelectorIsRestrictedToMainMenu(t *testing.T) {
	contentBytes, err := files.GetRPYContent("unren-language.rpy")
	if err != nil {
		t.Fatal(err)
	}
	content := string(contentBytes)

	screenStart := strings.Index(content, "screen unren_language_hotkey():")
	menuStart := strings.Index(content, "screen unren_language_menu():")
	if screenStart < 0 || menuStart <= screenStart {
		t.Fatal("language selector screens are missing or out of order")
	}
	hotkeyScreen := content[screenStart:menuStart]
	guard := strings.Index(hotkeyScreen, `if getattr(renpy.store, "main_menu", False):`)
	f6 := strings.Index(hotkeyScreen, `key "K_F6" action Show("unren_language_menu")`)
	buttonStart := strings.Index(hotkeyScreen, "button:")
	buttonAction := -1
	if buttonStart >= 0 {
		buttonRelative := strings.Index(hotkeyScreen[buttonStart:], `action Show("unren_language_menu")`)
		if buttonRelative >= 0 {
			buttonAction = buttonStart + buttonRelative
		}
	}
	if guard < 0 || f6 < guard || buttonStart < guard || buttonAction < buttonStart {
		t.Fatal("both F6 and the visible selector must be inside the main-menu guard")
	}
	if strings.Contains(hotkeyScreen[:guard], `key "K_F6"`) {
		t.Fatal("F6 must not be registered outside the main-menu guard")
	}
	if !strings.Contains(hotkeyScreen, `getattr(renpy.store, "main_menu", False)`) {
		t.Fatal("the selector must fail closed when the main-menu flag is unavailable")
	}
}

func TestLanguageSelectorKeepsNativeLanguageActions(t *testing.T) {
	contentBytes, err := files.GetRPYContent("unren-language.rpy")
	if err != nil {
		t.Fatal(err)
	}
	content := string(contentBytes)
	for _, required := range []string{
		`Language(None)`,
		`Language(language)`,
		`renpy.known_languages()`,
		`config.overlay_screens.append("unren_language_hotkey")`,
	} {
		if !strings.Contains(content, required) {
			t.Errorf("language selector is missing %q", required)
		}
	}
	if strings.Contains(content, "translator.languages") {
		t.Fatal("language selector must not mutate Ren'Py's internal translator registry")
	}
}
