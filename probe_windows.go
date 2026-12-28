package main

import (
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func probe() (Report, string) {
	var dir [512]uint16
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&dir[0])), 512)
	if n == 0 || n >= 512 {
		return Report{}, "System directory unavailable."
	}
	system := syscall.UTF16ToString(dir[:n])
	hid := syscall.NewLazyDLL(filepath.Join(system, "hid.dll"))
	cm := syscall.NewLazyDLL(filepath.Join(system, "cfgmgr32.dll"))
	var guid syscall.GUID
	hid.NewProc("HidD_GetHidGuid").Call(uintptr(unsafe.Pointer(&guid)))
	var count uint32
	rc, _, _ := cm.NewProc("CM_Get_Device_Interface_List_SizeW").Call(uintptr(unsafe.Pointer(&count)), uintptr(unsafe.Pointer(&guid)), 0, 0)
	if rc != 0 || count < 2 || count > 1<<22 {
		return Report{}, "Cannot size HID interface list."
	}
	paths := make([]uint16, count)
	rc, _, _ = cm.NewProc("CM_Get_Device_Interface_ListW").Call(uintptr(unsafe.Pointer(&guid)), 0, uintptr(unsafe.Pointer(&paths[0])), uintptr(count), 0)
	if rc != 0 {
		return Report{}, "HID enumeration failed. Retry once."
	}
	for len(paths) > 0 && paths[0] != 0 {
		path := syscall.UTF16ToString(paths)
		i := 0
		for i < len(paths) && paths[i] != 0 {
			i++
		}
		if i == len(paths) {
			break
		}
		paths = paths[i+1:]
		key := strings.ToLower(path)
		if !strings.HasPrefix(key, "\\\\?\\hid#wcom4830&") && !strings.HasPrefix(key, "\\\\?\\hid#wcom4831&") {
			continue
		}
		if r, ok := readStatus(hid, path); ok {
			return r, ""
		}
	}
	return Report{}, missing
}
func readStatus(hid *syscall.LazyDLL, path string) (Report, bool) {
	name, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return Report{}, false
	}
	h, err := syscall.CreateFile(name, 0, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0, 0)
	if err != nil {
		return Report{}, false
	}
	defer syscall.CloseHandle(h)
	var a struct {
		Size                              uint32
		Vendor, Product, Version, Padding uint16
	}
	a.Size = uint32(unsafe.Sizeof(a))
	ok, _, _ := hid.NewProc("HidD_GetAttributes").Call(uintptr(h), uintptr(unsafe.Pointer(&a)))
	if byte(ok) == 0 || !allowed(a.Vendor, a.Product) {
		return Report{}, false
	}
	var pp uintptr
	ok, _, _ = hid.NewProc("HidD_GetPreparsedData").Call(uintptr(h), uintptr(unsafe.Pointer(&pp)))
	if byte(ok) == 0 {
		return Report{}, false
	}
	defer hid.NewProc("HidD_FreePreparsedData").Call(pp)
	var caps [64]uint16
	status, _, _ := hid.NewProc("HidP_GetCaps").Call(pp, uintptr(unsafe.Pointer(&caps[0])))
	if status != 0x110000 || caps[0] != 0x11 || caps[1] != 0xff11 || caps[4] != 257 {
		return Report{}, false
	}
	var b [257]byte
	b[0] = 4
	ok, _, _ = hid.NewProc("HidD_GetFeature").Call(uintptr(h), uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
	if byte(ok) == 0 {
		return Report{}, false
	}
	return decode(a.Vendor, a.Product, b[:16])
}
