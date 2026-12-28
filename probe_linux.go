package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

func probe() (Report, string) {
	nodes, err := filepath.Glob("/sys/class/hidraw/hidraw*")
	if err != nil {
		return Report{}, "Cannot enumerate HID devices."
	}
	denied := false
	for _, node := range nodes {
		data, err := os.ReadFile(filepath.Join(node, "device", "uevent"))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			var bus uint32
			var v, p uint16
			if n, err := fmt.Sscanf(line, "HID_ID=%x:%x:%x", &bus, &v, &p); err != nil || n != 3 || bus != 0x18 || !allowed(v, p) {
				continue
			}
			fd, err := syscall.Open(filepath.Join("/dev", filepath.Base(node)), syscall.O_RDONLY|syscall.O_CLOEXEC, 0)
			if err != nil {
				denied = denied || os.IsPermission(err)
				continue
			}
			report, ok := readStatus(fd, v, p)
			syscall.Close(fd)
			if ok {
				return report, ""
			}
		}
	}
	if denied {
		return Report{}, "HID access denied. Ask your administrator for read access to the matching hidraw node."
	}
	return Report{}, missing
}
func readStatus(fd int, v, p uint16) (Report, bool) {
	// Recheck identity on the open fd in case the node was reused.
	var info struct {
		Bus             uint32
		Vendor, Product uint16
	}
	const rawInfo = 0x80084803 // HIDIOCGRAWINFO on Linux amd64
	_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), rawInfo, uintptr(unsafe.Pointer(&info)))
	if errno != 0 || info.Bus != 0x18 || info.Vendor != v || info.Product != p {
		return Report{}, false
	}
	var b [16]byte
	b[0] = 4
	const getFeature16 = 0xc0104807 // HIDIOCGFEATURE(16)
	n, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), getFeature16, uintptr(unsafe.Pointer(&b[0])))
	if errno != 0 || n != 16 {
		return Report{}, false
	}
	return decode(v, p, b[:])
}
