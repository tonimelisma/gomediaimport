//go:build darwin

package main

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/unix"
)

// getattrlist calls libSystem's getattrlist(2). golang.org/x/sys/unix exports no wrapper for it,
// so this binds the libSystem symbol the same way x/sys/unix binds its own wrappers: a
// trampoline (getattrlist_darwin.s) called through syscall.syscall6.
func getattrlist(path string, attrList *unix.Attrlist, buf []byte) error {
	p, err := unix.BytePtrFromString(path)
	if err != nil {
		return err
	}
	if len(buf) == 0 {
		return unix.EINVAL
	}
	_, _, errno := syscall_syscall6(
		libc_getattrlist_trampoline_addr,
		uintptr(unsafe.Pointer(p)),
		uintptr(unsafe.Pointer(attrList)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)),
		0,
		0,
	)
	if errno != 0 {
		return errno
	}
	return nil
}

//go:linkname syscall_syscall6 syscall.syscall6
func syscall_syscall6(fn, a1, a2, a3, a4, a5, a6 uintptr) (r1, r2 uintptr, err syscall.Errno)

var libc_getattrlist_trampoline_addr uintptr

//go:cgo_import_dynamic libc_getattrlist getattrlist "/usr/lib/libSystem.B.dylib"
