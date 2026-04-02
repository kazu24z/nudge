package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writePlist writes the launchd plist to dir/com.local.nudge.plist and returns the content.
func callWritePlist(t *testing.T, dir, nudgedPath string) string {
	t.Helper()
	err := writeLaunchdPlist(dir, nudgedPath)
	if err != nil {
		t.Fatalf("writeLaunchdPlist returned error: %v", err)
	}
	plistPath := filepath.Join(dir, "com.local.nudge.plist")
	data, err := os.ReadFile(plistPath)
	if err != nil {
		t.Fatalf("failed to read plist: %v", err)
	}
	return string(data)
}

func TestWriteLaunchdPlist_FileExists(t *testing.T) {
	dir := t.TempDir()
	nudgedPath := "/usr/local/bin/nudged"

	callWritePlist(t, dir, nudgedPath)

	plistPath := filepath.Join(dir, "com.local.nudge.plist")
	if _, err := os.Stat(plistPath); os.IsNotExist(err) {
		t.Error("plist file was not created")
	}
}

func TestWriteLaunchdPlist_ContainsLabel(t *testing.T) {
	dir := t.TempDir()
	content := callWritePlist(t, dir, "/usr/local/bin/nudged")

	if !strings.Contains(content, "com.local.nudge") {
		t.Errorf("plist does not contain label 'com.local.nudge':\n%s", content)
	}
}

func TestWriteLaunchdPlist_ContainsNudgedPath(t *testing.T) {
	dir := t.TempDir()
	nudgedPath := "/custom/path/to/nudged"
	content := callWritePlist(t, dir, nudgedPath)

	if !strings.Contains(content, nudgedPath) {
		t.Errorf("plist does not contain nudged path %q:\n%s", nudgedPath, content)
	}
}

func TestWriteLaunchdPlist_ContainsRunAtLoad(t *testing.T) {
	dir := t.TempDir()
	content := callWritePlist(t, dir, "/usr/local/bin/nudged")

	if !strings.Contains(content, "RunAtLoad") {
		t.Errorf("plist does not contain 'RunAtLoad':\n%s", content)
	}
}

func TestWriteLaunchdPlist_IsValidXML(t *testing.T) {
	dir := t.TempDir()
	content := callWritePlist(t, dir, "/usr/local/bin/nudged")

	if !strings.HasPrefix(strings.TrimSpace(content), "<?xml") {
		t.Errorf("plist does not start with XML declaration:\n%s", content)
	}
	if !strings.Contains(content, "</plist>") {
		t.Errorf("plist does not contain closing </plist> tag:\n%s", content)
	}
}

// --- systemd unit file tests ---

func callWriteSystemdUnit(t *testing.T, dir, nudgedPath string) string {
	t.Helper()
	err := writeSystemdUnit(dir, nudgedPath)
	if err != nil {
		t.Fatalf("writeSystemdUnit returned error: %v", err)
	}
	unitPath := filepath.Join(dir, "nudge.service")
	data, err := os.ReadFile(unitPath)
	if err != nil {
		t.Fatalf("failed to read unit file: %v", err)
	}
	return string(data)
}

func TestWriteSystemdUnit_FileExists(t *testing.T) {
	dir := t.TempDir()

	writeSystemdUnit(dir, "/usr/local/bin/nudged") //nolint:errcheck

	unitPath := filepath.Join(dir, "nudge.service")
	if _, err := os.Stat(unitPath); os.IsNotExist(err) {
		t.Error("unit file was not created")
	}
}

func TestWriteSystemdUnit_ContainsExecStart(t *testing.T) {
	dir := t.TempDir()
	nudgedPath := "/usr/local/bin/nudged"
	content := callWriteSystemdUnit(t, dir, nudgedPath)

	if !strings.Contains(content, "ExecStart="+nudgedPath) {
		t.Errorf("unit file does not contain ExecStart=%s:\n%s", nudgedPath, content)
	}
}

func TestWriteSystemdUnit_ContainsUnitSection(t *testing.T) {
	dir := t.TempDir()
	content := callWriteSystemdUnit(t, dir, "/usr/local/bin/nudged")

	if !strings.Contains(content, "[Unit]") {
		t.Errorf("unit file does not contain [Unit] section:\n%s", content)
	}
	if !strings.Contains(content, "[Service]") {
		t.Errorf("unit file does not contain [Service] section:\n%s", content)
	}
	if !strings.Contains(content, "[Install]") {
		t.Errorf("unit file does not contain [Install] section:\n%s", content)
	}
}

func TestWriteSystemdUnit_ContainsWantedBy(t *testing.T) {
	dir := t.TempDir()
	content := callWriteSystemdUnit(t, dir, "/usr/local/bin/nudged")

	if !strings.Contains(content, "WantedBy=default.target") {
		t.Errorf("unit file does not contain 'WantedBy=default.target':\n%s", content)
	}
}

func TestWriteSystemdUnit_ContainsRestart(t *testing.T) {
	dir := t.TempDir()
	content := callWriteSystemdUnit(t, dir, "/usr/local/bin/nudged")

	if !strings.Contains(content, "Restart=") {
		t.Errorf("unit file does not contain 'Restart=' directive:\n%s", content)
	}
}

// --- nudgedPath derivation test ---

func TestDeriveNudgedPath(t *testing.T) {
	selfPath := "/usr/local/bin/nudge"
	nudgedPath := deriveNudgedPath(selfPath)

	expected := "/usr/local/bin/nudged"
	if nudgedPath != expected {
		t.Errorf("deriveNudgedPath(%q) = %q, want %q", selfPath, nudgedPath, expected)
	}
}
