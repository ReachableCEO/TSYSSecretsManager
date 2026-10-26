package main

// Vaultwarden >= 1.37.4 requires `encryptedFor` (the user UUID) on every
// cipher create/edit body; missing it = Rocket HTML 422 pre-handler
// (failure class pwvault-cipher-create-422, hub receipt
// https://projects.knownelement.com/issues/966#note-14960).

import (
	"strings"
	"testing"
)

const testProfileID = "11111111-2222-3333-4444-555555555555"

// testUserKey is a throwaway 64-byte key: only shape matters here, the
// payload never leaves the test process.
var testUserKey = make([]byte, 64)

func TestBuildSecureNoteJSON_IncludesEncryptedFor(t *testing.T) {
	payload, err := BuildSecureNoteJSON(testUserKey, testProfileID, "item", "", "notes", nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	got, ok := payload["encryptedFor"].(string)
	if !ok {
		t.Fatalf("payload missing encryptedFor: %v", payload)
	}
	if got != testProfileID {
		t.Fatalf("encryptedFor = %q, want %q", got, testProfileID)
	}
}

func TestBuildSecureNoteJSON_MissingProfileIDIsExplicitError(t *testing.T) {
	_, err := BuildSecureNoteJSON(testUserKey, "", "item", "", "notes", nil, nil)
	if err == nil {
		t.Fatal("empty profile id must be an explicit error, not a silent empty encryptedFor")
	}
	if !strings.Contains(err.Error(), "encryptedFor") {
		t.Fatalf("error should name the missing field: %v", err)
	}
}

func TestBuildLoginJSON_IncludesEncryptedFor(t *testing.T) {
	payload, err := BuildLoginJSON(testUserKey, testProfileID, "item", "", "user", "pass", nil, nil, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	got, ok := payload["encryptedFor"].(string)
	if !ok {
		t.Fatalf("payload missing encryptedFor: %v", payload)
	}
	if got != testProfileID {
		t.Fatalf("encryptedFor = %q, want %q", got, testProfileID)
	}
}

func TestBuildLoginJSON_MissingProfileIDIsExplicitError(t *testing.T) {
	_, err := BuildLoginJSON(testUserKey, "", "item", "", "user", "pass", nil, nil, nil)
	if err == nil {
		t.Fatal("empty profile id must be an explicit error, not a silent empty encryptedFor")
	}
	if !strings.Contains(err.Error(), "encryptedFor") {
		t.Fatalf("error should name the missing field: %v", err)
	}
}
