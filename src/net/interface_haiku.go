// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package net

import (
	"internal/syscall/unix"
	"os"
	"syscall"
	"unsafe"
)

// If the ifindex is zero, interfaceTable returns mappings of all
// network interfaces. Otherwise it returns a mapping of a specific
// interface.
func interfaceTable(ifindex int) ([]Interface, error) {
	ifap, err := unix.Getifaddrs()
	if err != nil {
		return nil, os.NewSyscallError("getifaddrs", err)
	}
	defer unix.Freeifaddrs(ifap)

	// Every interface has one AF_LINK entry, which carries its index and
	// hardware address.
	var ift []Interface
	for ifa := ifap; ifa != nil; ifa = ifa.Next {
		if ifa.Addr == nil || ifa.Addr.Family != syscall.AF_LINK {
			continue
		}
		sdl := (*syscall.RawSockaddrDatalink)(unsafe.Pointer(ifa.Addr))
		if ifindex != 0 && ifindex != int(sdl.Index) {
			continue
		}
		ifi := Interface{
			Index: int(sdl.Index),
			Name:  ifaName(ifa),
			Flags: linkFlags(ifa.Flags),
		}
		if mtu, err := unix.InterfaceMTU(ifi.Name); err == nil {
			ifi.MTU = mtu
		}
		if n, a := int(sdl.Nlen), int(sdl.Alen); a > 0 && n+a <= len(sdl.Data) {
			ifi.HardwareAddr = make(HardwareAddr, a)
			copy(ifi.HardwareAddr, sdl.Data[n:n+a])
		}
		ift = append(ift, ifi)
		if ifindex != 0 {
			break
		}
	}
	return ift, nil
}

// ifaName returns ifa's interface name, a NUL-terminated C string.
func ifaName(ifa *unix.Ifaddrs) string {
	n := 0
	for n < syscall.IFNAMSIZ && *(*byte)(unsafe.Add(unsafe.Pointer(ifa.Name), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(ifa.Name, n))
}

func linkFlags(rawFlags uint32) Flags {
	var f Flags
	if rawFlags&syscall.IFF_UP != 0 {
		f |= FlagUp
	}
	if rawFlags&syscall.IFF_LINK != 0 {
		f |= FlagRunning
	}
	if rawFlags&syscall.IFF_BROADCAST != 0 {
		f |= FlagBroadcast
	}
	if rawFlags&syscall.IFF_LOOPBACK != 0 {
		f |= FlagLoopback
	}
	if rawFlags&syscall.IFF_POINTOPOINT != 0 {
		f |= FlagPointToPoint
	}
	if rawFlags&syscall.IFF_MULTICAST != 0 {
		f |= FlagMulticast
	}
	return f
}

// If the ifi is nil, interfaceAddrTable returns addresses for all
// network interfaces. Otherwise it returns addresses for a specific
// interface.
func interfaceAddrTable(ifi *Interface) ([]Addr, error) {
	ifap, err := unix.Getifaddrs()
	if err != nil {
		return nil, os.NewSyscallError("getifaddrs", err)
	}
	defer unix.Freeifaddrs(ifap)

	var ifat []Addr
	for ifa := ifap; ifa != nil; ifa = ifa.Next {
		if ifa.Addr == nil {
			continue
		}
		if ifi != nil && ifi.Name != ifaName(ifa) {
			continue
		}
		var ip IP
		var mask IPMask
		switch ifa.Addr.Family {
		case syscall.AF_INET:
			sa := (*syscall.RawSockaddrInet4)(unsafe.Pointer(ifa.Addr))
			ip = IPv4(sa.Addr[0], sa.Addr[1], sa.Addr[2], sa.Addr[3])
			mask = CIDRMask(8*IPv4len, 8*IPv4len)
			if nm := ifa.Netmask; nm != nil && nm.Family == syscall.AF_INET {
				m := (*syscall.RawSockaddrInet4)(unsafe.Pointer(nm)).Addr
				mask = IPv4Mask(m[0], m[1], m[2], m[3])
			}
		case syscall.AF_INET6:
			sa := (*syscall.RawSockaddrInet6)(unsafe.Pointer(ifa.Addr))
			ip = make(IP, IPv6len)
			copy(ip, sa.Addr[:])
			mask = CIDRMask(8*IPv6len, 8*IPv6len)
			if nm := ifa.Netmask; nm != nil && nm.Family == syscall.AF_INET6 {
				m := (*syscall.RawSockaddrInet6)(unsafe.Pointer(nm)).Addr
				mask = make(IPMask, IPv6len)
				copy(mask, m[:])
			}
		default:
			continue
		}
		ifat = append(ifat, &IPNet{IP: ip, Mask: mask})
	}
	return ifat, nil
}

// interfaceMulticastAddrTable returns addresses for a specific
// interface.
func interfaceMulticastAddrTable(ifi *Interface) ([]Addr, error) {
	return nil, nil
}
