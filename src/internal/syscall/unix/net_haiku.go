// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build haiku

package unix

import (
	"syscall"
	"unsafe"
)

//go:cgo_import_dynamic libc_getifaddrs getifaddrs "libnetwork.so"
//go:cgo_import_dynamic libc_freeifaddrs freeifaddrs "libnetwork.so"
//go:cgo_import_dynamic libc___ioctl __ioctl "libroot.so"

//go:linkname libc_getifaddrs libc_getifaddrs
//go:linkname libc_freeifaddrs libc_freeifaddrs
//go:linkname libc___ioctl libc___ioctl

var (
	libc_getifaddrs,
	libc_freeifaddrs,
	libc___ioctl uintptr
)

// Ifaddrs is struct ifaddrs from <ifaddrs.h>.
type Ifaddrs struct {
	Next    *Ifaddrs
	Name    *byte
	Flags   uint32
	Addr    *syscall.RawSockaddr
	Netmask *syscall.RawSockaddr
	Dstaddr *syscall.RawSockaddr
	Data    unsafe.Pointer
}

// Getifaddrs returns the system's list of interface addresses.
// The caller must free it with Freeifaddrs.
func Getifaddrs() (*Ifaddrs, error) {
	var ifa *Ifaddrs
	r, _, errno := syscall6(uintptr(unsafe.Pointer(&libc_getifaddrs)), 1,
		uintptr(unsafe.Pointer(&ifa)), 0, 0, 0, 0, 0)
	if int32(r) == -1 {
		return nil, errno
	}
	return ifa, nil
}

// Freeifaddrs frees a list returned by Getifaddrs.
func Freeifaddrs(ifa *Ifaddrs) {
	syscall6(uintptr(unsafe.Pointer(&libc_freeifaddrs)), 1,
		uintptr(unsafe.Pointer(ifa)), 0, 0, 0, 0, 0)
}

const _SIOCGIFMTU = 8922 // from <sys/sockio.h>

// ifreqMTU is struct ifreq from <net/if.h> with ifr_mtu as the union member.
type ifreqMTU struct {
	Name [syscall.IFNAMSIZ]byte
	MTU  int32
	_    [52]byte // rest of the union
}

// InterfaceMTU returns the MTU of the named network interface.
func InterfaceMTU(name string) (int, error) {
	var req ifreqMTU
	if len(name) >= len(req.Name) {
		return 0, syscall.EINVAL
	}
	copy(req.Name[:], name)
	s, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		return 0, err
	}
	defer syscall.Close(s)
	r, _, errno := syscall6(uintptr(unsafe.Pointer(&libc___ioctl)), 4,
		uintptr(s), _SIOCGIFMTU, uintptr(unsafe.Pointer(&req)), unsafe.Sizeof(req), 0, 0)
	if int32(r) == -1 {
		return 0, errno
	}
	return int(req.MTU), nil
}
