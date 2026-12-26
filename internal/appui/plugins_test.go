package appui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writePlugin(t *testing.T, dir, name, manifest string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestReadPluginManifest(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "hello")
	writePlugin(t, dir, "plugin.json", `{
		"id": "hello",
		"name": "Hello Plugin",
		"version": "1.2.3",
		"description": "Says hello",
		"author": "Tester",
		"commands": [
			{"id": "greet", "title": "打招呼", "description": "输出 hello", "command": "echo hello"}
		]
	}`)
	rec := readPluginDir(dir, "项目")
	if rec.loadErr != "" {
		t.Fatalf("loadErr = %q", rec.loadErr)
	}
	if rec.manifest.ID != "hello" || rec.manifest.Name != "Hello Plugin" || rec.manifest.Version != "1.2.3" {
		t.Errorf("manifest = %+v", rec.manifest)
	}
	if !rec.enabled {
		t.Errorf("plugin should default to enabled")
	}
	if len(rec.manifest.Commands) != 1 || rec.manifest.Commands[0].ID != "greet" {
		t.Errorf("commands = %+v", rec.manifest.Commands)
	}
}

func TestReadPluginMissingOrMalformed(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "broken")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	rec := readPluginDir(dir, "用户")
	if rec.loadErr == "" {
		t.Errorf("missing plugin.json should set loadErr")
	}
	if rec.manifest.Name != "broken" {
		t.Errorf("fallback name = %q, want broken", rec.manifest.Name)
	}

	writePlugin(t, dir, "plugin.json", `{ not json`)
	rec = readPluginDir(dir, "用户")
	if rec.loadErr == "" || !strings.Contains(rec.loadErr, "解析失败") {
		t.Errorf("malformed plugin.json loadErr = %q", rec.loadErr)
	}
}

func TestPluginDisabledByManifestAndStateOverride(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "disabled")
	writePlugin(t, dir, "plugin.json", `{"name": "Disabled", "enabled": false}`)
	rec := readPluginDir(dir, "用户")
	if rec.enabled {
		t.Errorf("manifest enabled=false should disable plugin")
	}

	dir2 := filepath.Join(t.TempDir(), "override")
	writePlugin(t, dir2, "plugin.json", `{"name": "Override"}`)
	pluginMu.Lock()
	if pluginStateDb == nil {
		pluginStateDb = map[string]bool{}
	}
	pluginStateDb[dir2] = false
	pluginMu.Unlock()
	rec = readPluginDir(dir2, "用户")
	if rec.enabled {
		t.Errorf("state override false should disable plugin")
	}
	pluginMu.Lock()
	delete(pluginStateDb, dir2)
	pluginMu.Unlock()
}

func TestDefaultPluginIDFallsBackToDirName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "MyPlugin")
	writePlugin(t, dir, "plugin.json", `{"description": "no id or name"}`)
	rec := readPluginDir(dir, "项目")
	if rec.loadErr != "" {
		t.Fatalf("loadErr = %q", rec.loadErr)
	}
	if rec.manifest.ID != "myplugin" {
		t.Errorf("ID = %q, want myplugin", rec.manifest.ID)
	}
	if rec.manifest.Name != "myplugin" {
		t.Errorf("Name = %q, want myplugin", rec.manifest.Name)
	}
}

func TestTruncateRunes(t *testing.T) {
	if got := truncateRunes("hello", 10); got != "hello" {
		t.Errorf("truncateRunes short = %q", got)
	}
	if got := truncateRunes("hello world", 5); got != "hello…" {
		t.Errorf("truncateRunes long = %q", got)
	}
	// multi-byte characters are counted as runes, not bytes
	if got := truncateRunes("你好世界", 2); got != "你好…" {
		t.Errorf("truncateRunes runes = %q", got)
	}
}
