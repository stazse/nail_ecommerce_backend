package models

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestUserPasswordIsNeverSerialized(t *testing.T) {
	data, err := json.Marshal(User{Username: "alice", Password: "hashed-secret"})
	if err != nil {
		t.Fatalf("marshal user: %v", err)
	}
	if strings.Contains(string(data), "hashed-secret") || strings.Contains(string(data), "password") {
		t.Fatalf("serialized user leaks password: %s", data)
	}
}
