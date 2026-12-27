//go:build !windows

package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStayAwake(t *testing.T) {
	old := stayAwakeFile
	defer func() { stayAwakeFile = old }()
	stayAwakeFile = filepath.Join(t.TempDir(), "awake.conf")
	s, _ := testServer(t)
	canSleepNow := func() bool {
		w := httptest.NewRecorder()
		s.config(w, nil)
		return strings.Contains(w.Body.String(), `"canSleep":true`)
	}
	if !canSleepNow() {
		t.Error("sleep must be offered normally")
	}
	if err := os.WriteFile(stayAwakeFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if canSleepNow() {
		t.Error("sleep is still offered")
	}
	if power("sleep") == nil {
		t.Error("sleep must be refused")
	}
}
