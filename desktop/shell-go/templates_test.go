package main

import (
	"os"
	"strings"
	"testing"
)

// Verifies that loading a key-configuration template fills the current page
// and that an undersized grid is refused with an explicit "too large" error
// instead of silently dropping keys.
func TestLoadTemplate(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "s32template")
	defer os.RemoveAll(tmp)
	t.Setenv("APPDATA", tmp)

	store, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}

	srv := &server{store: store}
	device := "aabbccddeeff"

	if _, err := store.RegisterDevice(device, "waveshare-esp32-p4-wifi6-touch-lcd-7b", "Board"); err != nil {
		t.Fatal(err)
	}

	result, err := store.ProfileOperation(device, map[string]any{"type": "create", "name": "Main"})
	if err != nil {
		t.Fatal(err)
	}

	profileID := ""

	if result != nil {
		profileID, _ = result["id"].(string)
	}

	if profileID == "" {
		profileID = findProfileName(store, device, "Main")
	}

	if profileID == "" {
		t.Fatal("no profile id")
	}

	// "window-shortcuts" has 6 keys authored against a 2x3 grid.
	// A 1x1 page must refuse it with an explicit message.
	_, err = srv.loadTemplate([]any{device, profileID, "window-shortcuts", 1, 1})
	if err == nil {
		t.Fatal("expected a too-small-grid error")
	}

	if !strings.Contains(err.Error(), "格子不匹配") {
		t.Fatalf("expected grid-size error, got: %v", err)
	}

	// A 2x3 page fits exactly.
	loaded, err := srv.loadTemplate([]any{device, profileID, "window-shortcuts", 2, 3})
	if err != nil {
		t.Fatalf("load into 2x3: %v", err)
	}

	profile, ok := loaded.(map[string]any)
	if !ok {
		t.Fatalf("load result is not a profile: %T", loaded)
	}

	pages, _ := profile["pages"].([]any)
	if len(pages) == 0 {
		t.Fatal("profile has no pages")
	}

	page, _ := pages[0].(map[string]any)
	keys, _ := page["keys"].([]any)

	if len(keys) != 6 {
		t.Fatalf("expected 6 loaded keys, got %d", len(keys))
	}

	first, _ := keys[0].(map[string]any)
	action, _ := first["action"].(map[string]any)

	if action["type"] != "hotkey" || action["key"] != "C" || action["ctrl"] != true {
		t.Fatalf("first key action wrong: %v", action)
	}
}
