package main

// ProfileIDFromSync: the user UUID from /api/sync feeds encryptedFor
// (required by Vaultwarden >= 1.37.4 on cipher create/edit).

import (
	"strings"
	"testing"
)

func TestProfileIDFromSync_ParsesProfileID(t *testing.T) {
	raw := []byte(`{"profile":{"id":"abc12345-0000-1111-2222-333333333333","key":"k","email":"x@y.z"},"folders":[],"ciphers":[]}`)
	pid, err := ProfileIDFromSync(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if pid != "abc12345-0000-1111-2222-333333333333" {
		t.Fatalf("profile id = %q, want the sync profile id", pid)
	}
}

func TestProfileIDFromSync_EmptyIDIsExplicitError(t *testing.T) {
	raw := []byte(`{"profile":{"key":"k"},"folders":[],"ciphers":[]}`)
	pid, err := ProfileIDFromSync(raw)
	if err == nil {
		t.Fatal("empty profile id must be an explicit error")
	}
	if pid != "" {
		t.Fatalf("expected empty id on error, got %q", pid)
	}
	if !strings.Contains(err.Error(), "profile id") {
		t.Fatalf("error should name the problem: %v", err)
	}
}

func TestProfileIDFromSync_BadJSONIsError(t *testing.T) {
	if _, err := ProfileIDFromSync([]byte("not json")); err == nil {
		t.Fatal("malformed sync payload must be an explicit error")
	}
}
