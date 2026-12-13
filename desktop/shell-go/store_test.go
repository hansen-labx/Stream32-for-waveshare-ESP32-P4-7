package main

import (
	"encoding/json"
	"os"
	"testing"
)

// Exercises the profile/page operations the deck editor relies on.
// Regression coverage for the 2.0.1 -> 2.0.2 fix: these used to be stubs
// or had the wrong return shape, which broke every editor action.
func TestDeckOperations(t *testing.T) {
	tmp, _ := os.MkdirTemp("", "s32store")
	defer os.RemoveAll(tmp)
	t.Setenv("APPDATA", tmp)

	store, err := NewStore()
	if err != nil {
		t.Fatal(err)
	}

	device := "aa11bb22cc33"
	board := "waveshare-esp32-p4-wifi6-touch-lcd-7b"

	d, err := store.RegisterDevice(device, board, "Test Board")
	if err != nil || d == nil {
		t.Fatalf("register: %v", err)
	}

	_, err = store.ProfileOperation(device, map[string]any{"type": "create", "name": "Work"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	created := findProfileName(store, device, "Work")

	_, err = store.ProfileOperation(device, map[string]any{"type": "duplicate", "profileId": created})
	if err != nil {
		t.Fatalf("duplicate: %v", err)
	}
	dup := findProfileName(store, device, "Work copy")

	_, err = store.ProfileOperation(device, map[string]any{"type": "rename", "profileId": dup, "name": "Renamed"})
	if err != nil {
		t.Fatalf("rename: %v", err)
	}
	if findProfileName(store, device, "Renamed") != dup {
		t.Fatal("rename not stored")
	}

	ops := []map[string]any{
		{"type": "select", "profileId": dup},
		{"type": "set-default", "profileId": dup},
		{"type": "set-active-page", "profileId": dup, "page": 0},
		{"type": "set-default-page", "profileId": dup, "page": 0},
	}
	for _, op := range ops {
		if _, err := store.ProfileOperation(device, op); err != nil {
			t.Fatalf("op %v: %v", op["type"], err)
		}
	}

	profile := getProfile(store, device, dup)
	saved, err := store.SaveProfile(device, dup, profile)
	if err != nil || saved == nil || saved["pages"] == nil {
		t.Fatalf("saveDeck: %v", err)
	}

	// Adding a page goes through saveDeck with the whole profile.
	b, _ := json.Marshal(profile)
	var p2 map[string]any
	json.Unmarshal(b, &p2)
	p2["pages"] = append(p2["pages"].([]any), map[string]any{
		"name": "Page 2", "appMatches": map[string]any{},
		"rows": 3, "cols": 3, "keys": []any{},
	})
	saved, err = store.SaveProfile(device, dup, p2)
	if err != nil || len(saved["pages"].([]any)) != 2 {
		t.Fatalf("add page: %v", err)
	}

	m, err := store.SaveProfiles(device, []any{
		map[string]any{"profileId": dup, "profile": p2},
	})
	if err != nil || m[dup] == nil {
		t.Fatalf("saveDeckProfiles: %v", err)
	}

	if _, err := store.ProfileOperation(device,
		map[string]any{"type": "delete", "profileId": created}); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if findProfileName(store, device, "Work") != "" {
		t.Fatal("delete not applied")
	}
}

func findProfileName(s *Store, device, name string) string {
	dev := s.Decks()["devices"].(map[string]any)[device].(map[string]any)
	for id, raw := range dev["profiles"].(map[string]any) {
		if raw.(map[string]any)["name"] == name {
			return id
		}
	}
	return ""
}

func getProfile(s *Store, device, id string) map[string]any {
	dev := s.Decks()["devices"].(map[string]any)[device].(map[string]any)
	return dev["profiles"].(map[string]any)[id].(map[string]any)
}
