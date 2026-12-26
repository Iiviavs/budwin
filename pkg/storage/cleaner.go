package storage

import (
	"golang.org/x/sys/windows"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"
)

const minimumAge = 7 * 24 * time.Hour

type StorageCategoryItem struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	SizeMb      float64 `json:"sizeMb"`
	Cleanable   bool    `json:"cleanable"`
	IconType    string  `json:"iconType"`
}
type StorageScanResult struct {
	TotalCleanableMb float64               `json:"totalCleanableMb"`
	Categories       []StorageCategoryItem `json:"categories"`
}

// TEMP/TMP overrides are not authorization to delete an arbitrary tree.
func cleanupRoots() []string {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" || !filepath.IsAbs(base) {
		return nil
	}
	return []string{filepath.Join(base, "Temp"), filepath.Join(base, "CrashDumps")}
}

// Pin directories against rename/deletion while walking, rejecting every kind
// of reparse point, including junctions.
func lockDirectory(path string) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	h, err := windows.CreateFile(p, windows.FILE_READ_ATTRIBUTES, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return 0, err
	}
	var info windows.ByHandleFileInformation
	err = windows.GetFileInformationByHandle(h, &info)
	if err != nil || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 {
		windows.CloseHandle(h)
		return 0, windows.ERROR_ACCESS_DENIED
	}
	return h, nil
}
func eligibleFile(info windows.ByHandleFileInformation, cutoff time.Time) bool {
	if info.FileAttributes&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_READONLY|windows.FILE_ATTRIBUTE_SYSTEM) != 0 || info.NumberOfLinks != 1 {
		return false
	}
	return time.Unix(0, info.LastWriteTime.Nanoseconds()).Before(cutoff)
}
func visitFile(path string, cutoff time.Time, remove bool) int64 {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".vhd" || ext == ".vhdx" || ext == ".sys" || strings.HasPrefix(strings.ToLower(filepath.Base(path)), "swap") {
		return 0
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0
	}
	// Exclusive access: a writable shared open does not prove a file is unused.
	h, err := windows.CreateFile(p, windows.FILE_READ_ATTRIBUTES|windows.DELETE, 0, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	var info windows.ByHandleFileInformation
	if windows.GetFileInformationByHandle(h, &info) != nil || !eligibleFile(info, cutoff) {
		return 0
	}
	if remove {
		// Delete the inspected handle, never reopen a potentially replaced path.
		deleteFile := byte(1)
		if windows.SetFileInformationByHandle(h, windows.FileDispositionInfo, &deleteFile, uint32(unsafe.Sizeof(deleteFile))) != nil {
			return 0
		}
	}
	return int64(uint64(info.FileSizeHigh)<<32 | uint64(info.FileSizeLow))
}
func walkLocked(dir string, cutoff time.Time, remove bool) int64 {
	h, err := lockDirectory(dir)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	var size int64
	for _, entry := range entries {
		path := filepath.Join(dir, entry.Name())
		if entry.IsDir() {
			size += walkLocked(path, cutoff, remove)
		} else {
			size += visitFile(path, cutoff, remove)
		}
	}
	return size
}
func cleanRoot(root string, remove bool) int64 {
	root = filepath.Clean(root)
	if !filepath.IsAbs(root) || strings.HasPrefix(root, `\\`) {
		return 0
	}
	// Pin ancestors too: refuse redirected profile paths instead of following
	// them outside the selected local tree.
	var handles []windows.Handle
	defer func() {
		for _, h := range handles {
			windows.CloseHandle(h)
		}
	}()
	for parent := filepath.Dir(root); ; parent = filepath.Dir(parent) {
		h, err := lockDirectory(parent)
		if err != nil {
			return 0
		}
		handles = append(handles, h)
		if parent == filepath.Dir(parent) {
			break
		}
	}
	return walkLocked(root, time.Now().Add(-minimumAge), remove)
}
func temporaryBytes(remove bool) int64 {
	var size int64
	for _, root := range cleanupRoots() {
		size += cleanRoot(root, remove)
	}
	return size
}
func ScanCleanableStorage() StorageScanResult {
	mb := math.Round(float64(temporaryBytes(false))/(1024*1024)*10) / 10
	return StorageScanResult{TotalCleanableMb: mb, Categories: []StorageCategoryItem{
		{ID: "temp", Name: "Old user temp files & crash dumps", Description: "Unused regular files older than 7 days. Locked files, links, system files and virtual disks are skipped.", SizeMb: mb, Cleanable: mb > 0.1, IconType: "trash"},
	}}
}
func CleanStorageCategory(categoryID string) float64 {
	if categoryID != "temp" && categoryID != "all" {
		return 0
	}
	return float64(temporaryBytes(true)) / (1024 * 1024)
}
func CleanTemporaryFiles() float64 { return CleanStorageCategory("temp") }
