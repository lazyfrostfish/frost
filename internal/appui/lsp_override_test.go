package appui

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"orbit/internal/orbit"
)

func TestSaveLSPOverridePersists(t *testing.T) {
	dir := t.TempDir()
	svc := orbit.New()
	a := New(svc)
	settingsFileMu.Lock()
	oldFile := settingsFile
	settingsFile = filepath.Join(dir, "settings.json")
	settingsFileMu.Unlock()
	defer func() {
		settingsFileMu.Lock()
		settingsFile = oldFile
		settingsFileMu.Unlock()
	}()
	oldOv := lspOverridesCopy()
	defer lspOverridesSig.Set(oldOv)
	oldCmd, oldArgs := lspSettingsEditCmd.Peek(), lspSettingsEditArgs.Peek()
	defer lspSettingsEditCmd.Set(oldCmd)
	defer lspSettingsEditArgs.Set(oldArgs)

	lspSettingsEditCmd.Set(`C:\Program Files\custom-lsp.exe`)
	lspSettingsEditArgs.Set(`--stdio --root "C:\Program Files\proj"`)
	a.saveLSPOverride("dotenv")

	deadline := time.Now().Add(2 * time.Second)
	var data []byte
	for {
		b, err := os.ReadFile(settingsFile)
		if err == nil && len(b) > 0 {
			data = b
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("settings.json was not written: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	var p persistedSettings
	if err := json.Unmarshal(data, &p); err != nil {
		t.Fatalf("settings.json invalid: %v", err)
	}
	ov, ok := p.LspOverrides["dotenv"]
	if !ok {
		t.Fatalf("lspOverrides missing dotenv: %+v", p.LspOverrides)
	}
	if ov.Command != `C:\Program Files\custom-lsp.exe` {
		t.Fatalf("saved command = %q", ov.Command)
	}
	if ov.Args != `--stdio --root "C:\Program Files\proj"` {
		t.Fatalf("saved args = %q", ov.Args)
	}
	// The parsed arguments preserve Windows backslashes inside quotes.
	args := parseArgsString(ov.Args)
	want := []string{"--stdio", "--root", `C:\Program Files\proj`}
	if len(args) != len(want) {
		t.Fatalf("parsed args = %#v, want %#v", args, want)
	}
	for i := range want {
		if args[i] != want[i] {
			t.Fatalf("parsed args = %#v, want %#v", args, want)
		}
	}
}
