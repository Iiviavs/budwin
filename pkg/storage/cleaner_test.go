package storage

import (
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func oldFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("preserve or delete"), 0600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(path, old, old); err != nil {
		t.Fatal(err)
	}
}
func TestCleanupPreservesRecentLockedProtectedAndLinkedFiles(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	root := filepath.Join(base, "Temp")
	eligible := filepath.Join(root, "old.tmp")
	oldFile(t, eligible)
	recent := filepath.Join(root, "recent.tmp")
	oldFile(t, recent)
	now := time.Now()
	if err := os.Chtimes(recent, now, now); err != nil {
		t.Fatal(err)
	}
	virtual := filepath.Join(root, "disk.vhdx")
	oldFile(t, virtual)
	locked := filepath.Join(root, "locked.tmp")
	oldFile(t, locked)
	p, _ := windows.UTF16PtrFromString(locked)
	h, err := windows.CreateFile(p, windows.GENERIC_READ, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(h)
	readOnly := filepath.Join(root, "readonly.tmp")
	oldFile(t, readOnly)
	if err := os.Chmod(readOnly, 0400); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(readOnly, 0600)
	hard := filepath.Join(root, "hard.tmp")
	oldFile(t, hard)
	alias := filepath.Join(root, "alias.tmp")
	if err := os.Link(hard, alias); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(base, "other", "keep.tmp")
	oldFile(t, outside)
	// Redirected TEMP is ignored.
	t.Setenv("TEMP", filepath.Dir(outside))
	t.Setenv("TMP", filepath.Dir(outside))
	freed := CleanStorageCategory("all")
	if freed <= 0 {
		t.Fatal("eligible file was not deleted")
	}
	if _, err := os.Stat(eligible); !os.IsNotExist(err) {
		t.Fatal("eligible file remains", err)
	}
	for _, path := range []string{recent, virtual, locked, readOnly, hard, alias, outside} {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("protected file removed: %s: %v", path, err)
		}
	}
	want := float64(len("preserve or delete")) / (1024 * 1024)
	if freed != want {
		t.Fatalf("reported %v MB, want actual deleted bytes %v", freed, want)
	}
}
func TestCleanupRejectsJunctions(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, "outside")
	keep := filepath.Join(target, "keep.tmp")
	oldFile(t, keep)
	root := filepath.Join(base, "Temp")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "junction")
	// Literal test-owned paths only; no destructive shell operation.
	cmd := exec.Command("cmd", "/c", "mklink", "/J", link, target)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("junction creation unavailable: %v %s", err, out)
	}
	defer os.Remove(link)
	if got := cleanRoot(root, true); got != 0 {
		t.Fatalf("deleted through junction: %d", got)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatal("junction target changed", err)
	}
	if got := cleanRoot(link, true); got != 0 {
		t.Fatal("root junction accepted")
	}
}
func TestUnsafeCategoriesAndGamePurgeAreNoOps(t *testing.T) {
	base := t.TempDir()
	t.Setenv("LOCALAPPDATA", base)
	keep := filepath.Join(base, "Steam", "htmlcache", "keep.tmp")
	oldFile(t, keep)
	for _, id := range []string{"shaders", "browsercache", "winupdate", "recyclebin", "unknown"} {
		if CleanStorageCategory(id) != 0 {
			t.Fatalf("unsafe category %q cleaned", id)
		}
	}
	for _, id := range []string{"all", "redist_game_Support", "steam_downloading_C_Steam"} {
		if PurgeGameDuplicates(id) != 0 {
			t.Fatal("unsafe game deletion allowed")
		}
	}
	result := ScanGameDuplicates()
	if result.DisabledReason == "" || len(result.Items) != 0 {
		t.Fatal("game scan must explain disabled state")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatal("active cache deleted")
	}
}
func TestMissingCleanupRootNeverFallsBackToWorkingDirectory(t *testing.T) {
	t.Setenv("LOCALAPPDATA", "")
	if roots := cleanupRoots(); len(roots) != 0 {
		t.Fatal(roots)
	}
	if CleanStorageCategory("all") != 0 {
		t.Fatal("missing environment must fail closed")
	}
}
