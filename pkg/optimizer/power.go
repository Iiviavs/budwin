package optimizer

import (
	"fmt"
	"golang.org/x/sys/windows"
	"unsafe"
)

var powerDLL = windows.NewLazySystemDLL("powrprof.dll")
var powerGetActive = powerDLL.NewProc("PowerGetActiveScheme")
var powerSetActive = powerDLL.NewProc("PowerSetActiveScheme")
var powerReadAC = powerDLL.NewProc("PowerReadACValueIndex")
var powerReadDC = powerDLL.NewProc("PowerReadDCValueIndex")

func activePowerGUID() (string, error) {
	var ptr *windows.GUID
	r, _, _ := powerGetActive.Call(0, uintptr(unsafe.Pointer(&ptr)))
	if r != 0 {
		return "", windows.Errno(r)
	}
	if ptr == nil {
		return "", fmt.Errorf("Windows returned no active power plan")
	}
	defer windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(ptr))))
	return ptr.String(), nil
}
func activatePowerGUID(value string) error {
	guid, err := windows.GUIDFromString(value)
	if err != nil {
		return err
	}
	r, _, _ := powerSetActive.Call(0, uintptr(unsafe.Pointer(&guid)))
	if r != 0 {
		return windows.Errno(r)
	}
	actual, err := activePowerGUID()
	if err != nil {
		return err
	}
	if actual != guid.String() {
		return fmt.Errorf("power plan change could not be verified")
	}
	return nil
}
func readPowerIndex(plan, setting string, ac bool) (uint32, error) {
	guid, err := windows.GUIDFromString(plan)
	if err != nil {
		return 0, err
	}
	sub, _ := windows.GUIDFromString("{54533251-82be-4824-96c1-47b60b740d00}")
	key, err := windows.GUIDFromString(setting)
	if err != nil {
		return 0, err
	}
	var value uint32
	proc := powerReadAC
	if !ac {
		proc = powerReadDC
	}
	r, _, _ := proc.Call(0, uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&sub)), uintptr(unsafe.Pointer(&key)), uintptr(unsafe.Pointer(&value)))
	if r != 0 {
		return 0, windows.Errno(r)
	}
	return value, nil
}
